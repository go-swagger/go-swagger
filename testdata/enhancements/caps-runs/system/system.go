// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

// Package system declares the same model as its sibling package, so the definition names collide and get the package
// name as a prefix.
package system

// ACMEChallengeType is a challenge type.
//
// swagger:model
type ACMEChallengeType string
