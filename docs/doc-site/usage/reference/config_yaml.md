```yaml
acceptdefinitionsonly: false
allowenumci: false
apipackage: ""
cliappname: ""
clientpackage: ""
clipackage: ""
compatibilitymode: ""
copyright: ""
defaultconsumes: application/json
defaultproduces: application/json
defaultscheme: http
dumpdata: false
ensuretarget: false
excludespec: false
existingmodels: ""
flagstrategy: ""
flattenopts:
    basepath: ""
    continueonerror: false
    expand: false
    keepnames: false
    minimal: true
    removeunused: false
    verbose: true
formatting:
    gofumpt:
        enabled: false
        langversion: ""
ignoreoperations: false
implementationpackage: ""
includecli: false
includehandler: false
includemain: false
includemodel: false
includeparameters: false
includeresponses: false
includesupport: false
includeurlbuilder: false
includevalidator: true
isclient: false
ismarkdown: false
languageopts:
    reservedwords:
        - break
        - default
        - func
        - interface
        - select
        - case
        - defer
        - go
        - map
        - struct
        - chan
        - else
        - goto
        - package
        - switch
        - const
        - fallthrough
        - if
        - range
        - type
        - continue
        - for
        - import
        - return
        - var
legacynaming: false
mainpackage: ""
markdownoutput: ""
modelpackage: ""
name: ""
nodefaultomitempty: false
principal: any
principalcustomiface: false
propertiesspecorder: false
regenerateconfigureapi: false
restricted: false
returnerrors: false
rooted: ""
sections:
    application:
        - filename: ""
          name: server
          skipexists: false
          skipformat: false
          source: serverServer
          target: ""
        - filename: ""
          name: builder
          skipexists: false
          skipformat: false
          source: serverBuilder
          target: ""
        - filename: ""
          name: doc
          skipexists: false
          skipformat: false
          source: serverDoc
          target: ""
        - filename: ""
          name: embedded_spec
          skipexists: false
          skipformat: false
          source: swaggerJsonEmbed
          target: ""
        - filename: ""
          name: configure
          skipexists: true
          skipformat: false
          source: serverConfigureapi
          target: ""
    operations: []
serverpackage: ""
skiptagpackages: false
spec: ""
strictadditionalproperties: false
strictresponders: false
target: .
template: ""
templatedir: ""
templateplugin: ""
validatespec: false
wantsgetters: false
wantsrootederrorpath: false
wantsstringer: false
withgorungogenerate: false
withsprig: false
withxml: false
```
