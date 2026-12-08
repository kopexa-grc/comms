// Copyright (c) Kopexa GmbH
// SPDX-License-Identifier: BUSL-1.1

package comms

import (
	"errors"
	"fmt"
	"net/mail"
	"strings"
)

// SupportedLanguages defines the valid language codes for email templates.
var SupportedLanguages = map[string]bool{
	"en": true,
	"de": true,
}

// Recipient represents an email recipient with their contact information.
// It provides methods for validation and formatting of recipient data.
type Recipient struct {
	// Email is the recipient's email address
	Email string `json:"email"`
	// FirstName is the recipient's first name
	FirstName string `json:"first_name"`
	// LastName is the recipient's last name
	LastName string `json:"last_name"`
	// Language is the recipient's preferred language (e.g., "en", "de")
	Language string `json:"language"`
}

var ErrEmailRequired = errors.New("email is required")

// NewRecipient creates a new Recipient instance with the given information.
// All fields are optional except email, which will be validated when needed.
func NewRecipient(email, firstName, lastName string) Recipient {
	return Recipient{
		Email:     strings.TrimSpace(email),
		FirstName: strings.TrimSpace(firstName),
		LastName:  strings.TrimSpace(lastName),
	}
}

// Validate checks if the recipient's data is valid.
// It ensures that the email address is present.
//
// Returns an error if:
// - The email address is empty
func (r *Recipient) Validate() error {
	if r.Email == "" {
		return fmt.Errorf("%w", ErrEmailRequired)
	}

	return nil
}

// Name returns the recipient's full name.
// If both first and last name are empty, it returns an empty string.
func (r *Recipient) Name() string {
	firstName := strings.TrimSpace(r.FirstName)
	lastName := strings.TrimSpace(r.LastName)

	if firstName == "" && lastName == "" {
		return ""
	}

	return strings.TrimSpace(fmt.Sprintf("%s %s", firstName, lastName))
}

// String returns the recipient as an RFC 5322 address suitable for a To header.
// The display name is quoted or RFC 2047 encoded as needed, so names containing
// characters such as '@', '"', ',', '<', '>' or non-ASCII letters still yield a
// parseable address, e.g. `"First Last" <email@example.com>`. Without a name it
// returns just "email@example.com".
func (r Recipient) String() string {
	email := strings.TrimSpace(r.Email)

	name := r.Name()
	if name == "" {
		return email
	}

	return (&mail.Address{Name: name, Address: email}).String()
}

// Lang returns the recipient's preferred language.
// If the language is empty or not supported, it returns the default language (English).
func (r Recipient) Lang() string {
	lang := strings.ToLower(strings.TrimSpace(r.Language))
	if lang == "" || !SupportedLanguages[lang] {
		return DefaultLanguage
	}

	return lang
}
