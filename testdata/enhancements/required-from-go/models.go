// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

// Package requiredfromgo exercises the --infer-required and --validation-tags flags of generate spec.
package requiredfromgo

// Pet has one field for each way a property becomes required, or stays optional.
//
// swagger:model Pet
type Pet struct {
	// required: true
	ID   *int64 `json:"id"`
	Kind string `json:"kind"`
	Name string `json:"name" validate:"required,min=3"`

	Owner *string `json:"owner" binding:"required"`
	Note  string  `json:"note,omitempty"`
	Size  int     `json:"size,omitzero"`

	// required: false
	Color string `json:"color" validate:"required"`
}
