// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package gentest

import (
	"net/http"
	"reflect"
	"regexp"
	"strings"
	"sync"
	"testing"

	"github.com/go-openapi/loads"
	"github.com/go-openapi/runtime/middleware"

	"github.com/go-openapi/codegen/gentesting"
)

// Server is the contract of a generated server. It serves the handler of the generated API, such as PetsAPI,
// with a [gentesting.Stub] for each operation handler, and checks it with the methods of [gentesting.Server]:
// Serves, Binds, Refuses.
//
// An operation is named by its Go name, such as "GetPet". Until [Server.Replies] sets its responder,
// an operation answers 501 Not Implemented. Give each subtest its own Server when they set different replies.
type Server struct {
	*gentesting.Server

	mu  sync.Mutex
	ops map[string]*operation
}

type operation struct {
	pkg   *gentesting.Package // the package of the handler, such as restapi/operations/pets
	reply reflect.Value       // a middleware.Responder
}

var newAPI = regexp.MustCompile(`^New\w+API$`)

// NewServer builds the API of the server generated in the module modulePath, with the default package names:
// restapi for the spec, restapi/operations for the API. drv holds the packages built from the target.
//
// It fails t when the API cannot be built, or when its Validate method finds a handler missing.
func NewServer(t *testing.T, drv *gentesting.Driver, modulePath string) *Server {
	t.Helper()

	restapi := mustPackage(t, drv, modulePath+"/restapi")
	operations := mustPackage(t, drv, modulePath+"/restapi/operations")

	doc := analyzedSpec(t, restapi)
	api := newAPIEntry(t, operations, doc)

	s := &Server{ops: make(map[string]*operation)}
	stubs := s.setHandlers(t, drv, api)

	if results := call(t, api, "Validate"); results[0].Interface() != nil {
		t.Fatalf("gentest: %s: %v", api.Symbol(), results[0].Interface())
	}

	handler, ok := gentesting.As[http.Handler](call(t, api, "Serve", nil)[0])
	if !ok {
		t.Fatalf("gentest: %s.Serve does not return an http.Handler", api.Symbol())
	}

	s.Server = gentesting.NewServer(handler, stubs...)

	return s
}

// Replies sets the responder of the operation name, such as "GetPet", for every request from now on.
func (s *Server) Replies(t *testing.T, name string, r Responder) *Server {
	t.Helper()

	op := s.operation(t, name)
	reply := r.build(t, op.pkg)

	s.mu.Lock()
	defer s.mu.Unlock()

	op.reply = reply

	return s
}

func (s *Server) operation(t *testing.T, name string) *operation {
	t.Helper()

	s.mu.Lock()
	defer s.mu.Unlock()

	op, ok := s.ops[name]
	if !ok {
		t.Fatalf("gentest: no operation %s", name)
	}

	return op
}

// setHandlers sets a stub on each handler field of the API, such as PetsGetPetHandler of type pets.GetPetHandler.
// The stub has the func type of the handler, pets.GetPetHandlerFunc, and is named after it: "GetPet".
func (s *Server) setHandlers(t *testing.T, drv *gentesting.Driver, api gentesting.Entry) []*gentesting.Stub {
	t.Helper()

	value, _ := api.Elem()
	responderType := reflect.TypeFor[middleware.Responder]()

	var stubs []*gentesting.Stub
	for _, field := range value.Fields() {
		entry, _ := value.Field(field)
		handlerType := entry.Type()
		if handlerType.Kind() != reflect.Interface || !strings.HasSuffix(handlerType.Name(), "Handler") {
			continue
		}

		pkg := mustPackage(t, drv, handlerType.PkgPath())
		funcEntry, ok := pkg.Type(handlerType.Name() + "Func")
		if !ok {
			continue
		}

		name := strings.TrimSuffix(handlerType.Name(), "Handler")
		op := &operation{pkg: pkg, reply: reflect.ValueOf(middleware.NotImplemented("gentest: no reply set for " + name))}
		s.ops[name] = op

		stub := gentesting.NewStub(name, funcEntry.Type(), func([]gentesting.Entry) []reflect.Value {
			s.mu.Lock()
			defer s.mu.Unlock()

			out := reflect.New(responderType).Elem()
			out.Set(op.reply)

			return []reflect.Value{out}
		})

		if err := entry.Set(stub.Func()); err != nil {
			t.Fatalf("gentest: %v", err)
		}

		stubs = append(stubs, stub)
	}

	return stubs
}

// Responder is a responder of a generated server, such as GetPetOK, built by its constructor NewGetPetOK.
type Responder struct {
	name   string
	args   []any
	fields []responderField
}

type responderField struct {
	name  string
	value any
	doc   string // a JSON document to decode into the field, when value is nil
}

// Reply returns the responder name, such as "GetPetOK", built by calling its constructor with args:
// Reply("GetPetDefault", 500) calls NewGetPetDefault(500).
func Reply(name string, args ...any) Responder {
	return Responder{name: name, args: args}
}

// WithPayload returns a copy of the responder with its Payload decoded from the JSON document doc.
func (r Responder) WithPayload(doc string) Responder {
	return r.with(responderField{name: "Payload", doc: doc})
}

// With returns a copy of the responder with the field name set to v, converted to the type of the field,
// such as a response header: With("XRateLimit", 10).
func (r Responder) With(name string, v any) Responder {
	return r.with(responderField{name: name, value: v})
}

func (r Responder) with(f responderField) Responder {
	r.fields = append(append([]responderField(nil), r.fields...), f)

	return r
}

// build calls the constructor of the responder in pkg, sets the fields, and checks that the result
// is a middleware.Responder.
func (r Responder) build(t *testing.T, pkg *gentesting.Package) reflect.Value {
	t.Helper()

	constructor, ok := pkg.Func("New" + r.name)
	if !ok {
		t.Fatalf("gentest: no responder constructor New%s in %s", r.name, pkg.Path)
	}

	results, err := constructor.Call(r.args...)
	if err != nil {
		t.Fatalf("gentest: %v", err)
	}

	value := results[0]
	for _, f := range r.fields {
		if f.doc != "" {
			err = value.SetFieldJSON(f.name, f.doc)
		} else {
			err = value.SetField(f.name, f.value)
		}

		if err != nil {
			t.Fatalf("gentest: %s: %v", r.name, err)
		}
	}

	if _, ok := gentesting.As[middleware.Responder](value); !ok {
		t.Fatalf("gentest: %s is not a middleware.Responder", value.Type())
	}

	return value.Value()
}

func mustPackage(t *testing.T, drv *gentesting.Driver, path string) *gentesting.Package {
	t.Helper()

	pkg, ok := drv.Package(path)
	if !ok {
		t.Fatalf("gentest: no package %s", path)
	}

	return pkg
}

// analyzedSpec loads the spec embedded in the restapi package, SwaggerJSON.
func analyzedSpec(t *testing.T, restapi *gentesting.Package) *loads.Document {
	t.Helper()

	v, ok := restapi.Var("SwaggerJSON")
	if !ok {
		t.Fatalf("gentest: no var SwaggerJSON in %s", restapi.Path)
	}

	raw, ok := gentesting.As[[]byte](v)
	if !ok {
		t.Fatalf("gentest: SwaggerJSON in %s is a %T, want []byte", restapi.Path, v.Value())
	}

	doc, err := loads.Analyzed(raw, "")
	if err != nil {
		t.Fatalf("gentest: loading SwaggerJSON: %v", err)
	}

	return doc
}

// newAPIEntry calls the API constructor of the operations package, such as NewPetsAPI.
func newAPIEntry(t *testing.T, operations *gentesting.Package, doc *loads.Document) gentesting.Entry {
	t.Helper()

	var names []string
	for sym := range operations.Symbols(gentesting.SymbolFunc) {
		if newAPI.MatchString(sym.Name) {
			names = append(names, sym.Name)
		}
	}

	if len(names) != 1 {
		t.Fatalf("gentest: want one API constructor New*API in %s, found %v", operations.Path, names)
	}

	constructor, _ := operations.Func(names[0])
	results, err := constructor.Call(doc)
	if err != nil {
		t.Fatalf("gentest: %v", err)
	}

	return results[0]
}
