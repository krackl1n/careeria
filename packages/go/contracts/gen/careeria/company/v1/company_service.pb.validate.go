// Code generated. DO NOT EDIT.

package companyv1

import (
	"bytes"
	"errors"
	"fmt"
	"net"
	"net/mail"
	"net/url"
	"regexp"
	"sort"
	"strings"
	"time"
	"unicode/utf8"

	"google.golang.org/protobuf/types/known/anypb"
)

var (
	_ = bytes.MinRead
	_ = errors.New("")
	_ = fmt.Print
	_ = utf8.UTFMax
	_ = (*regexp.Regexp)(nil)
	_ = (*strings.Reader)(nil)
	_ = net.IPv4len
	_ = time.Duration(0)
	_ = (*url.URL)(nil)
	_ = (*mail.Address)(nil)
	_ = anypb.Any{}
	_ = sort.Sort
)

var _company_service_uuidPattern = regexp.MustCompile("^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$")

func (m *RegistrationInput) Validate() error {
	return m.validate(false)
}

func (m *RegistrationInput) ValidateAll() error {
	return m.validate(true)
}

func (m *RegistrationInput) validate(all bool) error {
	if m == nil {
		return nil
	}

	var errors []error

	if !_RegistrationInput_Country_Pattern.MatchString(m.GetCountry()) {
		err := RegistrationInputValidationError{
			field:  "Country",
			reason: "value does not match regex pattern \"^([A-Z]{2})?$\"",
		}
		if !all {
			return err
		}
		errors = append(errors, err)
	}

	if len(errors) > 0 {
		return RegistrationInputMultiError(errors)
	}

	return nil
}

type RegistrationInputMultiError []error

func (m RegistrationInputMultiError) Error() string {
	msgs := make([]string, 0, len(m))
	for _, err := range m {
		msgs = append(msgs, err.Error())
	}
	return strings.Join(msgs, "; ")
}

func (m RegistrationInputMultiError) AllErrors() []error { return m }

type RegistrationInputValidationError struct {
	field  string
	reason string
	cause  error
	key    bool
}

func (e RegistrationInputValidationError) Field() string { return e.field }

func (e RegistrationInputValidationError) Reason() string { return e.reason }

func (e RegistrationInputValidationError) Cause() error { return e.cause }

func (e RegistrationInputValidationError) Key() bool { return e.key }

func (e RegistrationInputValidationError) ErrorName() string {
	return "RegistrationInputValidationError"
}

func (e RegistrationInputValidationError) Error() string {
	cause := ""
	if e.cause != nil {
		cause = fmt.Sprintf(" | caused by: %v", e.cause)
	}

	key := ""
	if e.key {
		key = "key for "
	}

	return fmt.Sprintf(
		"invalid %sRegistrationInput.%s: %s%s",
		key,
		e.field,
		e.reason,
		cause)
}

var _ error = RegistrationInputValidationError{}

var _ interface {
	Field() string
	Reason() string
	Key() bool
	Cause() error
	ErrorName() string
} = RegistrationInputValidationError{}

var _RegistrationInput_Country_Pattern = regexp.MustCompile("^([A-Z]{2})?$")

func (m *CompanyDetailsInput) Validate() error {
	return m.validate(false)
}

func (m *CompanyDetailsInput) ValidateAll() error {
	return m.validate(true)
}

func (m *CompanyDetailsInput) validate(all bool) error {
	if m == nil {
		return nil
	}

	var errors []error

	if utf8.RuneCountInString(m.GetName()) < 1 {
		err := CompanyDetailsInputValidationError{
			field:  "Name",
			reason: "value length must be at least 1 runes",
		}
		if !all {
			return err
		}
		errors = append(errors, err)
	}

	if !_CompanyDetailsInput_Name_Pattern.MatchString(m.GetName()) {
		err := CompanyDetailsInputValidationError{
			field:  "Name",
			reason: "value does not match regex pattern \"\\\\S\"",
		}
		if !all {
			return err
		}
		errors = append(errors, err)
	}

	if m.GetWebsiteUrl() != "" {

		if uri, err := url.Parse(m.GetWebsiteUrl()); err != nil {
			err = CompanyDetailsInputValidationError{
				field:  "WebsiteUrl",
				reason: "value must be a valid URI",
				cause:  err,
			}
			if !all {
				return err
			}
			errors = append(errors, err)
		} else if !uri.IsAbs() {
			err := CompanyDetailsInputValidationError{
				field:  "WebsiteUrl",
				reason: "value must be absolute",
			}
			if !all {
				return err
			}
			errors = append(errors, err)
		}

		if !_CompanyDetailsInput_WebsiteUrl_Pattern.MatchString(m.GetWebsiteUrl()) {
			err := CompanyDetailsInputValidationError{
				field:  "WebsiteUrl",
				reason: "value does not match regex pattern \"^https?://\"",
			}
			if !all {
				return err
			}
			errors = append(errors, err)
		}

	}

	if all {
		switch v := interface{}(m.GetRegistration()).(type) {
		case interface{ ValidateAll() error }:
			if err := v.ValidateAll(); err != nil {
				errors = append(errors, CompanyDetailsInputValidationError{
					field:  "Registration",
					reason: "embedded message failed validation",
					cause:  err,
				})
			}
		case interface{ Validate() error }:
			if err := v.Validate(); err != nil {
				errors = append(errors, CompanyDetailsInputValidationError{
					field:  "Registration",
					reason: "embedded message failed validation",
					cause:  err,
				})
			}
		}
	} else if v, ok := interface{}(m.GetRegistration()).(interface{ Validate() error }); ok {
		if err := v.Validate(); err != nil {
			return CompanyDetailsInputValidationError{
				field:  "Registration",
				reason: "embedded message failed validation",
				cause:  err,
			}
		}
	}

	if len(errors) > 0 {
		return CompanyDetailsInputMultiError(errors)
	}

	return nil
}

type CompanyDetailsInputMultiError []error

func (m CompanyDetailsInputMultiError) Error() string {
	msgs := make([]string, 0, len(m))
	for _, err := range m {
		msgs = append(msgs, err.Error())
	}
	return strings.Join(msgs, "; ")
}

func (m CompanyDetailsInputMultiError) AllErrors() []error { return m }

type CompanyDetailsInputValidationError struct {
	field  string
	reason string
	cause  error
	key    bool
}

func (e CompanyDetailsInputValidationError) Field() string { return e.field }

func (e CompanyDetailsInputValidationError) Reason() string { return e.reason }

func (e CompanyDetailsInputValidationError) Cause() error { return e.cause }

func (e CompanyDetailsInputValidationError) Key() bool { return e.key }

func (e CompanyDetailsInputValidationError) ErrorName() string {
	return "CompanyDetailsInputValidationError"
}

func (e CompanyDetailsInputValidationError) Error() string {
	cause := ""
	if e.cause != nil {
		cause = fmt.Sprintf(" | caused by: %v", e.cause)
	}

	key := ""
	if e.key {
		key = "key for "
	}

	return fmt.Sprintf(
		"invalid %sCompanyDetailsInput.%s: %s%s",
		key,
		e.field,
		e.reason,
		cause)
}

var _ error = CompanyDetailsInputValidationError{}

var _ interface {
	Field() string
	Reason() string
	Key() bool
	Cause() error
	ErrorName() string
} = CompanyDetailsInputValidationError{}

var _CompanyDetailsInput_Name_Pattern = regexp.MustCompile("\\S")

var _CompanyDetailsInput_WebsiteUrl_Pattern = regexp.MustCompile("^https?://")

func (m *CreateCompanyRequest) Validate() error {
	return m.validate(false)
}

func (m *CreateCompanyRequest) ValidateAll() error {
	return m.validate(true)
}

func (m *CreateCompanyRequest) validate(all bool) error {
	if m == nil {
		return nil
	}

	var errors []error

	if err := m._validateUuid(m.GetCreateRequestId()); err != nil {
		err = CreateCompanyRequestValidationError{
			field:  "CreateRequestId",
			reason: "value must be a valid UUID",
			cause:  err,
		}
		if !all {
			return err
		}
		errors = append(errors, err)
	}

	if m.GetDetails() == nil {
		err := CreateCompanyRequestValidationError{
			field:  "Details",
			reason: "value is required",
		}
		if !all {
			return err
		}
		errors = append(errors, err)
	}

	if all {
		switch v := interface{}(m.GetDetails()).(type) {
		case interface{ ValidateAll() error }:
			if err := v.ValidateAll(); err != nil {
				errors = append(errors, CreateCompanyRequestValidationError{
					field:  "Details",
					reason: "embedded message failed validation",
					cause:  err,
				})
			}
		case interface{ Validate() error }:
			if err := v.Validate(); err != nil {
				errors = append(errors, CreateCompanyRequestValidationError{
					field:  "Details",
					reason: "embedded message failed validation",
					cause:  err,
				})
			}
		}
	} else if v, ok := interface{}(m.GetDetails()).(interface{ Validate() error }); ok {
		if err := v.Validate(); err != nil {
			return CreateCompanyRequestValidationError{
				field:  "Details",
				reason: "embedded message failed validation",
				cause:  err,
			}
		}
	}

	if len(errors) > 0 {
		return CreateCompanyRequestMultiError(errors)
	}

	return nil
}

func (m *CreateCompanyRequest) _validateUuid(uuid string) error {
	if matched := _company_service_uuidPattern.MatchString(uuid); !matched {
		return errors.New("invalid uuid format")
	}

	return nil
}

type CreateCompanyRequestMultiError []error

func (m CreateCompanyRequestMultiError) Error() string {
	msgs := make([]string, 0, len(m))
	for _, err := range m {
		msgs = append(msgs, err.Error())
	}
	return strings.Join(msgs, "; ")
}

func (m CreateCompanyRequestMultiError) AllErrors() []error { return m }

type CreateCompanyRequestValidationError struct {
	field  string
	reason string
	cause  error
	key    bool
}

func (e CreateCompanyRequestValidationError) Field() string { return e.field }

func (e CreateCompanyRequestValidationError) Reason() string { return e.reason }

func (e CreateCompanyRequestValidationError) Cause() error { return e.cause }

func (e CreateCompanyRequestValidationError) Key() bool { return e.key }

func (e CreateCompanyRequestValidationError) ErrorName() string {
	return "CreateCompanyRequestValidationError"
}

func (e CreateCompanyRequestValidationError) Error() string {
	cause := ""
	if e.cause != nil {
		cause = fmt.Sprintf(" | caused by: %v", e.cause)
	}

	key := ""
	if e.key {
		key = "key for "
	}

	return fmt.Sprintf(
		"invalid %sCreateCompanyRequest.%s: %s%s",
		key,
		e.field,
		e.reason,
		cause)
}

var _ error = CreateCompanyRequestValidationError{}

var _ interface {
	Field() string
	Reason() string
	Key() bool
	Cause() error
	ErrorName() string
} = CreateCompanyRequestValidationError{}

func (m *CreateCompanyResponse) Validate() error {
	return m.validate(false)
}

func (m *CreateCompanyResponse) ValidateAll() error {
	return m.validate(true)
}

func (m *CreateCompanyResponse) validate(all bool) error {
	if m == nil {
		return nil
	}

	var errors []error

	if all {
		switch v := interface{}(m.GetCompany()).(type) {
		case interface{ ValidateAll() error }:
			if err := v.ValidateAll(); err != nil {
				errors = append(errors, CreateCompanyResponseValidationError{
					field:  "Company",
					reason: "embedded message failed validation",
					cause:  err,
				})
			}
		case interface{ Validate() error }:
			if err := v.Validate(); err != nil {
				errors = append(errors, CreateCompanyResponseValidationError{
					field:  "Company",
					reason: "embedded message failed validation",
					cause:  err,
				})
			}
		}
	} else if v, ok := interface{}(m.GetCompany()).(interface{ Validate() error }); ok {
		if err := v.Validate(); err != nil {
			return CreateCompanyResponseValidationError{
				field:  "Company",
				reason: "embedded message failed validation",
				cause:  err,
			}
		}
	}

	if all {
		switch v := interface{}(m.GetOwner()).(type) {
		case interface{ ValidateAll() error }:
			if err := v.ValidateAll(); err != nil {
				errors = append(errors, CreateCompanyResponseValidationError{
					field:  "Owner",
					reason: "embedded message failed validation",
					cause:  err,
				})
			}
		case interface{ Validate() error }:
			if err := v.Validate(); err != nil {
				errors = append(errors, CreateCompanyResponseValidationError{
					field:  "Owner",
					reason: "embedded message failed validation",
					cause:  err,
				})
			}
		}
	} else if v, ok := interface{}(m.GetOwner()).(interface{ Validate() error }); ok {
		if err := v.Validate(); err != nil {
			return CreateCompanyResponseValidationError{
				field:  "Owner",
				reason: "embedded message failed validation",
				cause:  err,
			}
		}
	}

	if len(errors) > 0 {
		return CreateCompanyResponseMultiError(errors)
	}

	return nil
}

type CreateCompanyResponseMultiError []error

func (m CreateCompanyResponseMultiError) Error() string {
	msgs := make([]string, 0, len(m))
	for _, err := range m {
		msgs = append(msgs, err.Error())
	}
	return strings.Join(msgs, "; ")
}

func (m CreateCompanyResponseMultiError) AllErrors() []error { return m }

type CreateCompanyResponseValidationError struct {
	field  string
	reason string
	cause  error
	key    bool
}

func (e CreateCompanyResponseValidationError) Field() string { return e.field }

func (e CreateCompanyResponseValidationError) Reason() string { return e.reason }

func (e CreateCompanyResponseValidationError) Cause() error { return e.cause }

func (e CreateCompanyResponseValidationError) Key() bool { return e.key }

func (e CreateCompanyResponseValidationError) ErrorName() string {
	return "CreateCompanyResponseValidationError"
}

func (e CreateCompanyResponseValidationError) Error() string {
	cause := ""
	if e.cause != nil {
		cause = fmt.Sprintf(" | caused by: %v", e.cause)
	}

	key := ""
	if e.key {
		key = "key for "
	}

	return fmt.Sprintf(
		"invalid %sCreateCompanyResponse.%s: %s%s",
		key,
		e.field,
		e.reason,
		cause)
}

var _ error = CreateCompanyResponseValidationError{}

var _ interface {
	Field() string
	Reason() string
	Key() bool
	Cause() error
	ErrorName() string
} = CreateCompanyResponseValidationError{}

func (m *GetCompanyRequest) Validate() error {
	return m.validate(false)
}

func (m *GetCompanyRequest) ValidateAll() error {
	return m.validate(true)
}

func (m *GetCompanyRequest) validate(all bool) error {
	if m == nil {
		return nil
	}

	var errors []error

	if err := m._validateUuid(m.GetCompanyId()); err != nil {
		err = GetCompanyRequestValidationError{
			field:  "CompanyId",
			reason: "value must be a valid UUID",
			cause:  err,
		}
		if !all {
			return err
		}
		errors = append(errors, err)
	}

	if len(errors) > 0 {
		return GetCompanyRequestMultiError(errors)
	}

	return nil
}

func (m *GetCompanyRequest) _validateUuid(uuid string) error {
	if matched := _company_service_uuidPattern.MatchString(uuid); !matched {
		return errors.New("invalid uuid format")
	}

	return nil
}

type GetCompanyRequestMultiError []error

func (m GetCompanyRequestMultiError) Error() string {
	msgs := make([]string, 0, len(m))
	for _, err := range m {
		msgs = append(msgs, err.Error())
	}
	return strings.Join(msgs, "; ")
}

func (m GetCompanyRequestMultiError) AllErrors() []error { return m }

type GetCompanyRequestValidationError struct {
	field  string
	reason string
	cause  error
	key    bool
}

func (e GetCompanyRequestValidationError) Field() string { return e.field }

func (e GetCompanyRequestValidationError) Reason() string { return e.reason }

func (e GetCompanyRequestValidationError) Cause() error { return e.cause }

func (e GetCompanyRequestValidationError) Key() bool { return e.key }

func (e GetCompanyRequestValidationError) ErrorName() string {
	return "GetCompanyRequestValidationError"
}

func (e GetCompanyRequestValidationError) Error() string {
	cause := ""
	if e.cause != nil {
		cause = fmt.Sprintf(" | caused by: %v", e.cause)
	}

	key := ""
	if e.key {
		key = "key for "
	}

	return fmt.Sprintf(
		"invalid %sGetCompanyRequest.%s: %s%s",
		key,
		e.field,
		e.reason,
		cause)
}

var _ error = GetCompanyRequestValidationError{}

var _ interface {
	Field() string
	Reason() string
	Key() bool
	Cause() error
	ErrorName() string
} = GetCompanyRequestValidationError{}

func (m *GetCompanyResponse) Validate() error {
	return m.validate(false)
}

func (m *GetCompanyResponse) ValidateAll() error {
	return m.validate(true)
}

func (m *GetCompanyResponse) validate(all bool) error {
	if m == nil {
		return nil
	}

	var errors []error

	if all {
		switch v := interface{}(m.GetCompany()).(type) {
		case interface{ ValidateAll() error }:
			if err := v.ValidateAll(); err != nil {
				errors = append(errors, GetCompanyResponseValidationError{
					field:  "Company",
					reason: "embedded message failed validation",
					cause:  err,
				})
			}
		case interface{ Validate() error }:
			if err := v.Validate(); err != nil {
				errors = append(errors, GetCompanyResponseValidationError{
					field:  "Company",
					reason: "embedded message failed validation",
					cause:  err,
				})
			}
		}
	} else if v, ok := interface{}(m.GetCompany()).(interface{ Validate() error }); ok {
		if err := v.Validate(); err != nil {
			return GetCompanyResponseValidationError{
				field:  "Company",
				reason: "embedded message failed validation",
				cause:  err,
			}
		}
	}

	if len(errors) > 0 {
		return GetCompanyResponseMultiError(errors)
	}

	return nil
}

type GetCompanyResponseMultiError []error

func (m GetCompanyResponseMultiError) Error() string {
	msgs := make([]string, 0, len(m))
	for _, err := range m {
		msgs = append(msgs, err.Error())
	}
	return strings.Join(msgs, "; ")
}

func (m GetCompanyResponseMultiError) AllErrors() []error { return m }

type GetCompanyResponseValidationError struct {
	field  string
	reason string
	cause  error
	key    bool
}

func (e GetCompanyResponseValidationError) Field() string { return e.field }

func (e GetCompanyResponseValidationError) Reason() string { return e.reason }

func (e GetCompanyResponseValidationError) Cause() error { return e.cause }

func (e GetCompanyResponseValidationError) Key() bool { return e.key }

func (e GetCompanyResponseValidationError) ErrorName() string {
	return "GetCompanyResponseValidationError"
}

func (e GetCompanyResponseValidationError) Error() string {
	cause := ""
	if e.cause != nil {
		cause = fmt.Sprintf(" | caused by: %v", e.cause)
	}

	key := ""
	if e.key {
		key = "key for "
	}

	return fmt.Sprintf(
		"invalid %sGetCompanyResponse.%s: %s%s",
		key,
		e.field,
		e.reason,
		cause)
}

var _ error = GetCompanyResponseValidationError{}

var _ interface {
	Field() string
	Reason() string
	Key() bool
	Cause() error
	ErrorName() string
} = GetCompanyResponseValidationError{}

func (m *UpdateCompanyRequest) Validate() error {
	return m.validate(false)
}

func (m *UpdateCompanyRequest) ValidateAll() error {
	return m.validate(true)
}

func (m *UpdateCompanyRequest) validate(all bool) error {
	if m == nil {
		return nil
	}

	var errors []error

	if err := m._validateUuid(m.GetCompanyId()); err != nil {
		err = UpdateCompanyRequestValidationError{
			field:  "CompanyId",
			reason: "value must be a valid UUID",
			cause:  err,
		}
		if !all {
			return err
		}
		errors = append(errors, err)
	}

	if m.GetExpectedVersion() <= 0 {
		err := UpdateCompanyRequestValidationError{
			field:  "ExpectedVersion",
			reason: "value must be greater than 0",
		}
		if !all {
			return err
		}
		errors = append(errors, err)
	}

	if m.GetDetails() == nil {
		err := UpdateCompanyRequestValidationError{
			field:  "Details",
			reason: "value is required",
		}
		if !all {
			return err
		}
		errors = append(errors, err)
	}

	if all {
		switch v := interface{}(m.GetDetails()).(type) {
		case interface{ ValidateAll() error }:
			if err := v.ValidateAll(); err != nil {
				errors = append(errors, UpdateCompanyRequestValidationError{
					field:  "Details",
					reason: "embedded message failed validation",
					cause:  err,
				})
			}
		case interface{ Validate() error }:
			if err := v.Validate(); err != nil {
				errors = append(errors, UpdateCompanyRequestValidationError{
					field:  "Details",
					reason: "embedded message failed validation",
					cause:  err,
				})
			}
		}
	} else if v, ok := interface{}(m.GetDetails()).(interface{ Validate() error }); ok {
		if err := v.Validate(); err != nil {
			return UpdateCompanyRequestValidationError{
				field:  "Details",
				reason: "embedded message failed validation",
				cause:  err,
			}
		}
	}

	if len(errors) > 0 {
		return UpdateCompanyRequestMultiError(errors)
	}

	return nil
}

func (m *UpdateCompanyRequest) _validateUuid(uuid string) error {
	if matched := _company_service_uuidPattern.MatchString(uuid); !matched {
		return errors.New("invalid uuid format")
	}

	return nil
}

type UpdateCompanyRequestMultiError []error

func (m UpdateCompanyRequestMultiError) Error() string {
	msgs := make([]string, 0, len(m))
	for _, err := range m {
		msgs = append(msgs, err.Error())
	}
	return strings.Join(msgs, "; ")
}

func (m UpdateCompanyRequestMultiError) AllErrors() []error { return m }

type UpdateCompanyRequestValidationError struct {
	field  string
	reason string
	cause  error
	key    bool
}

func (e UpdateCompanyRequestValidationError) Field() string { return e.field }

func (e UpdateCompanyRequestValidationError) Reason() string { return e.reason }

func (e UpdateCompanyRequestValidationError) Cause() error { return e.cause }

func (e UpdateCompanyRequestValidationError) Key() bool { return e.key }

func (e UpdateCompanyRequestValidationError) ErrorName() string {
	return "UpdateCompanyRequestValidationError"
}

func (e UpdateCompanyRequestValidationError) Error() string {
	cause := ""
	if e.cause != nil {
		cause = fmt.Sprintf(" | caused by: %v", e.cause)
	}

	key := ""
	if e.key {
		key = "key for "
	}

	return fmt.Sprintf(
		"invalid %sUpdateCompanyRequest.%s: %s%s",
		key,
		e.field,
		e.reason,
		cause)
}

var _ error = UpdateCompanyRequestValidationError{}

var _ interface {
	Field() string
	Reason() string
	Key() bool
	Cause() error
	ErrorName() string
} = UpdateCompanyRequestValidationError{}

func (m *UpdateCompanyResponse) Validate() error {
	return m.validate(false)
}

func (m *UpdateCompanyResponse) ValidateAll() error {
	return m.validate(true)
}

func (m *UpdateCompanyResponse) validate(all bool) error {
	if m == nil {
		return nil
	}

	var errors []error

	if all {
		switch v := interface{}(m.GetCompany()).(type) {
		case interface{ ValidateAll() error }:
			if err := v.ValidateAll(); err != nil {
				errors = append(errors, UpdateCompanyResponseValidationError{
					field:  "Company",
					reason: "embedded message failed validation",
					cause:  err,
				})
			}
		case interface{ Validate() error }:
			if err := v.Validate(); err != nil {
				errors = append(errors, UpdateCompanyResponseValidationError{
					field:  "Company",
					reason: "embedded message failed validation",
					cause:  err,
				})
			}
		}
	} else if v, ok := interface{}(m.GetCompany()).(interface{ Validate() error }); ok {
		if err := v.Validate(); err != nil {
			return UpdateCompanyResponseValidationError{
				field:  "Company",
				reason: "embedded message failed validation",
				cause:  err,
			}
		}
	}

	if len(errors) > 0 {
		return UpdateCompanyResponseMultiError(errors)
	}

	return nil
}

type UpdateCompanyResponseMultiError []error

func (m UpdateCompanyResponseMultiError) Error() string {
	msgs := make([]string, 0, len(m))
	for _, err := range m {
		msgs = append(msgs, err.Error())
	}
	return strings.Join(msgs, "; ")
}

func (m UpdateCompanyResponseMultiError) AllErrors() []error { return m }

type UpdateCompanyResponseValidationError struct {
	field  string
	reason string
	cause  error
	key    bool
}

func (e UpdateCompanyResponseValidationError) Field() string { return e.field }

func (e UpdateCompanyResponseValidationError) Reason() string { return e.reason }

func (e UpdateCompanyResponseValidationError) Cause() error { return e.cause }

func (e UpdateCompanyResponseValidationError) Key() bool { return e.key }

func (e UpdateCompanyResponseValidationError) ErrorName() string {
	return "UpdateCompanyResponseValidationError"
}

func (e UpdateCompanyResponseValidationError) Error() string {
	cause := ""
	if e.cause != nil {
		cause = fmt.Sprintf(" | caused by: %v", e.cause)
	}

	key := ""
	if e.key {
		key = "key for "
	}

	return fmt.Sprintf(
		"invalid %sUpdateCompanyResponse.%s: %s%s",
		key,
		e.field,
		e.reason,
		cause)
}

var _ error = UpdateCompanyResponseValidationError{}

var _ interface {
	Field() string
	Reason() string
	Key() bool
	Cause() error
	ErrorName() string
} = UpdateCompanyResponseValidationError{}

func (m *SubmitVerificationRequest) Validate() error {
	return m.validate(false)
}

func (m *SubmitVerificationRequest) ValidateAll() error {
	return m.validate(true)
}

func (m *SubmitVerificationRequest) validate(all bool) error {
	if m == nil {
		return nil
	}

	var errors []error

	if err := m._validateUuid(m.GetCompanyId()); err != nil {
		err = SubmitVerificationRequestValidationError{
			field:  "CompanyId",
			reason: "value must be a valid UUID",
			cause:  err,
		}
		if !all {
			return err
		}
		errors = append(errors, err)
	}

	if m.GetExpectedCompanyVersion() <= 0 {
		err := SubmitVerificationRequestValidationError{
			field:  "ExpectedCompanyVersion",
			reason: "value must be greater than 0",
		}
		if !all {
			return err
		}
		errors = append(errors, err)
	}

	if err := m._validateUuid(m.GetCreateRequestId()); err != nil {
		err = SubmitVerificationRequestValidationError{
			field:  "CreateRequestId",
			reason: "value must be a valid UUID",
			cause:  err,
		}
		if !all {
			return err
		}
		errors = append(errors, err)
	}

	if len(errors) > 0 {
		return SubmitVerificationRequestMultiError(errors)
	}

	return nil
}

func (m *SubmitVerificationRequest) _validateUuid(uuid string) error {
	if matched := _company_service_uuidPattern.MatchString(uuid); !matched {
		return errors.New("invalid uuid format")
	}

	return nil
}

type SubmitVerificationRequestMultiError []error

func (m SubmitVerificationRequestMultiError) Error() string {
	msgs := make([]string, 0, len(m))
	for _, err := range m {
		msgs = append(msgs, err.Error())
	}
	return strings.Join(msgs, "; ")
}

func (m SubmitVerificationRequestMultiError) AllErrors() []error { return m }

type SubmitVerificationRequestValidationError struct {
	field  string
	reason string
	cause  error
	key    bool
}

func (e SubmitVerificationRequestValidationError) Field() string { return e.field }

func (e SubmitVerificationRequestValidationError) Reason() string { return e.reason }

func (e SubmitVerificationRequestValidationError) Cause() error { return e.cause }

func (e SubmitVerificationRequestValidationError) Key() bool { return e.key }

func (e SubmitVerificationRequestValidationError) ErrorName() string {
	return "SubmitVerificationRequestValidationError"
}

func (e SubmitVerificationRequestValidationError) Error() string {
	cause := ""
	if e.cause != nil {
		cause = fmt.Sprintf(" | caused by: %v", e.cause)
	}

	key := ""
	if e.key {
		key = "key for "
	}

	return fmt.Sprintf(
		"invalid %sSubmitVerificationRequest.%s: %s%s",
		key,
		e.field,
		e.reason,
		cause)
}

var _ error = SubmitVerificationRequestValidationError{}

var _ interface {
	Field() string
	Reason() string
	Key() bool
	Cause() error
	ErrorName() string
} = SubmitVerificationRequestValidationError{}

func (m *SubmitVerificationResponse) Validate() error {
	return m.validate(false)
}

func (m *SubmitVerificationResponse) ValidateAll() error {
	return m.validate(true)
}

func (m *SubmitVerificationResponse) validate(all bool) error {
	if m == nil {
		return nil
	}

	var errors []error

	if all {
		switch v := interface{}(m.GetVerificationRequest()).(type) {
		case interface{ ValidateAll() error }:
			if err := v.ValidateAll(); err != nil {
				errors = append(errors, SubmitVerificationResponseValidationError{
					field:  "VerificationRequest",
					reason: "embedded message failed validation",
					cause:  err,
				})
			}
		case interface{ Validate() error }:
			if err := v.Validate(); err != nil {
				errors = append(errors, SubmitVerificationResponseValidationError{
					field:  "VerificationRequest",
					reason: "embedded message failed validation",
					cause:  err,
				})
			}
		}
	} else if v, ok := interface{}(m.GetVerificationRequest()).(interface{ Validate() error }); ok {
		if err := v.Validate(); err != nil {
			return SubmitVerificationResponseValidationError{
				field:  "VerificationRequest",
				reason: "embedded message failed validation",
				cause:  err,
			}
		}
	}

	if len(errors) > 0 {
		return SubmitVerificationResponseMultiError(errors)
	}

	return nil
}

type SubmitVerificationResponseMultiError []error

func (m SubmitVerificationResponseMultiError) Error() string {
	msgs := make([]string, 0, len(m))
	for _, err := range m {
		msgs = append(msgs, err.Error())
	}
	return strings.Join(msgs, "; ")
}

func (m SubmitVerificationResponseMultiError) AllErrors() []error { return m }

type SubmitVerificationResponseValidationError struct {
	field  string
	reason string
	cause  error
	key    bool
}

func (e SubmitVerificationResponseValidationError) Field() string { return e.field }

func (e SubmitVerificationResponseValidationError) Reason() string { return e.reason }

func (e SubmitVerificationResponseValidationError) Cause() error { return e.cause }

func (e SubmitVerificationResponseValidationError) Key() bool { return e.key }

func (e SubmitVerificationResponseValidationError) ErrorName() string {
	return "SubmitVerificationResponseValidationError"
}

func (e SubmitVerificationResponseValidationError) Error() string {
	cause := ""
	if e.cause != nil {
		cause = fmt.Sprintf(" | caused by: %v", e.cause)
	}

	key := ""
	if e.key {
		key = "key for "
	}

	return fmt.Sprintf(
		"invalid %sSubmitVerificationResponse.%s: %s%s",
		key,
		e.field,
		e.reason,
		cause)
}

var _ error = SubmitVerificationResponseValidationError{}

var _ interface {
	Field() string
	Reason() string
	Key() bool
	Cause() error
	ErrorName() string
} = SubmitVerificationResponseValidationError{}

func (m *DecideVerificationRequest) Validate() error {
	return m.validate(false)
}

func (m *DecideVerificationRequest) ValidateAll() error {
	return m.validate(true)
}

func (m *DecideVerificationRequest) validate(all bool) error {
	if m == nil {
		return nil
	}

	var errors []error

	if err := m._validateUuid(m.GetCompanyId()); err != nil {
		err = DecideVerificationRequestValidationError{
			field:  "CompanyId",
			reason: "value must be a valid UUID",
			cause:  err,
		}
		if !all {
			return err
		}
		errors = append(errors, err)
	}

	if err := m._validateUuid(m.GetVerificationRequestId()); err != nil {
		err = DecideVerificationRequestValidationError{
			field:  "VerificationRequestId",
			reason: "value must be a valid UUID",
			cause:  err,
		}
		if !all {
			return err
		}
		errors = append(errors, err)
	}

	if m.GetExpectedCompanyVersion() <= 0 {
		err := DecideVerificationRequestValidationError{
			field:  "ExpectedCompanyVersion",
			reason: "value must be greater than 0",
		}
		if !all {
			return err
		}
		errors = append(errors, err)
	}

	if m.GetExpectedVersion() <= 0 {
		err := DecideVerificationRequestValidationError{
			field:  "ExpectedVersion",
			reason: "value must be greater than 0",
		}
		if !all {
			return err
		}
		errors = append(errors, err)
	}

	if _, ok := _DecideVerificationRequest_Decision_NotInLookup[m.GetDecision()]; ok {
		err := DecideVerificationRequestValidationError{
			field:  "Decision",
			reason: "value must not be in list [VERIFICATION_DECISION_UNSPECIFIED]",
		}
		if !all {
			return err
		}
		errors = append(errors, err)
	}

	if _, ok := VerificationDecision_name[int32(m.GetDecision())]; !ok {
		err := DecideVerificationRequestValidationError{
			field:  "Decision",
			reason: "value must be one of the defined enum values",
		}
		if !all {
			return err
		}
		errors = append(errors, err)
	}

	if len(errors) > 0 {
		return DecideVerificationRequestMultiError(errors)
	}

	return nil
}

func (m *DecideVerificationRequest) _validateUuid(uuid string) error {
	if matched := _company_service_uuidPattern.MatchString(uuid); !matched {
		return errors.New("invalid uuid format")
	}

	return nil
}

type DecideVerificationRequestMultiError []error

func (m DecideVerificationRequestMultiError) Error() string {
	msgs := make([]string, 0, len(m))
	for _, err := range m {
		msgs = append(msgs, err.Error())
	}
	return strings.Join(msgs, "; ")
}

func (m DecideVerificationRequestMultiError) AllErrors() []error { return m }

type DecideVerificationRequestValidationError struct {
	field  string
	reason string
	cause  error
	key    bool
}

func (e DecideVerificationRequestValidationError) Field() string { return e.field }

func (e DecideVerificationRequestValidationError) Reason() string { return e.reason }

func (e DecideVerificationRequestValidationError) Cause() error { return e.cause }

func (e DecideVerificationRequestValidationError) Key() bool { return e.key }

func (e DecideVerificationRequestValidationError) ErrorName() string {
	return "DecideVerificationRequestValidationError"
}

func (e DecideVerificationRequestValidationError) Error() string {
	cause := ""
	if e.cause != nil {
		cause = fmt.Sprintf(" | caused by: %v", e.cause)
	}

	key := ""
	if e.key {
		key = "key for "
	}

	return fmt.Sprintf(
		"invalid %sDecideVerificationRequest.%s: %s%s",
		key,
		e.field,
		e.reason,
		cause)
}

var _ error = DecideVerificationRequestValidationError{}

var _ interface {
	Field() string
	Reason() string
	Key() bool
	Cause() error
	ErrorName() string
} = DecideVerificationRequestValidationError{}

var _DecideVerificationRequest_Decision_NotInLookup = map[VerificationDecision]struct{}{
	0: {},
}

func (m *DecideVerificationResponse) Validate() error {
	return m.validate(false)
}

func (m *DecideVerificationResponse) ValidateAll() error {
	return m.validate(true)
}

func (m *DecideVerificationResponse) validate(all bool) error {
	if m == nil {
		return nil
	}

	var errors []error

	if all {
		switch v := interface{}(m.GetVerificationRequest()).(type) {
		case interface{ ValidateAll() error }:
			if err := v.ValidateAll(); err != nil {
				errors = append(errors, DecideVerificationResponseValidationError{
					field:  "VerificationRequest",
					reason: "embedded message failed validation",
					cause:  err,
				})
			}
		case interface{ Validate() error }:
			if err := v.Validate(); err != nil {
				errors = append(errors, DecideVerificationResponseValidationError{
					field:  "VerificationRequest",
					reason: "embedded message failed validation",
					cause:  err,
				})
			}
		}
	} else if v, ok := interface{}(m.GetVerificationRequest()).(interface{ Validate() error }); ok {
		if err := v.Validate(); err != nil {
			return DecideVerificationResponseValidationError{
				field:  "VerificationRequest",
				reason: "embedded message failed validation",
				cause:  err,
			}
		}
	}

	if len(errors) > 0 {
		return DecideVerificationResponseMultiError(errors)
	}

	return nil
}

type DecideVerificationResponseMultiError []error

func (m DecideVerificationResponseMultiError) Error() string {
	msgs := make([]string, 0, len(m))
	for _, err := range m {
		msgs = append(msgs, err.Error())
	}
	return strings.Join(msgs, "; ")
}

func (m DecideVerificationResponseMultiError) AllErrors() []error { return m }

type DecideVerificationResponseValidationError struct {
	field  string
	reason string
	cause  error
	key    bool
}

func (e DecideVerificationResponseValidationError) Field() string { return e.field }

func (e DecideVerificationResponseValidationError) Reason() string { return e.reason }

func (e DecideVerificationResponseValidationError) Cause() error { return e.cause }

func (e DecideVerificationResponseValidationError) Key() bool { return e.key }

func (e DecideVerificationResponseValidationError) ErrorName() string {
	return "DecideVerificationResponseValidationError"
}

func (e DecideVerificationResponseValidationError) Error() string {
	cause := ""
	if e.cause != nil {
		cause = fmt.Sprintf(" | caused by: %v", e.cause)
	}

	key := ""
	if e.key {
		key = "key for "
	}

	return fmt.Sprintf(
		"invalid %sDecideVerificationResponse.%s: %s%s",
		key,
		e.field,
		e.reason,
		cause)
}

var _ error = DecideVerificationResponseValidationError{}

var _ interface {
	Field() string
	Reason() string
	Key() bool
	Cause() error
	ErrorName() string
} = DecideVerificationResponseValidationError{}

func (m *BlockCompanyRequest) Validate() error {
	return m.validate(false)
}

func (m *BlockCompanyRequest) ValidateAll() error {
	return m.validate(true)
}

func (m *BlockCompanyRequest) validate(all bool) error {
	if m == nil {
		return nil
	}

	var errors []error

	if err := m._validateUuid(m.GetCompanyId()); err != nil {
		err = BlockCompanyRequestValidationError{
			field:  "CompanyId",
			reason: "value must be a valid UUID",
			cause:  err,
		}
		if !all {
			return err
		}
		errors = append(errors, err)
	}

	if m.GetExpectedVersion() <= 0 {
		err := BlockCompanyRequestValidationError{
			field:  "ExpectedVersion",
			reason: "value must be greater than 0",
		}
		if !all {
			return err
		}
		errors = append(errors, err)
	}

	if utf8.RuneCountInString(m.GetReason()) < 1 {
		err := BlockCompanyRequestValidationError{
			field:  "Reason",
			reason: "value length must be at least 1 runes",
		}
		if !all {
			return err
		}
		errors = append(errors, err)
	}

	if !_BlockCompanyRequest_Reason_Pattern.MatchString(m.GetReason()) {
		err := BlockCompanyRequestValidationError{
			field:  "Reason",
			reason: "value does not match regex pattern \"\\\\S\"",
		}
		if !all {
			return err
		}
		errors = append(errors, err)
	}

	if len(errors) > 0 {
		return BlockCompanyRequestMultiError(errors)
	}

	return nil
}

func (m *BlockCompanyRequest) _validateUuid(uuid string) error {
	if matched := _company_service_uuidPattern.MatchString(uuid); !matched {
		return errors.New("invalid uuid format")
	}

	return nil
}

type BlockCompanyRequestMultiError []error

func (m BlockCompanyRequestMultiError) Error() string {
	msgs := make([]string, 0, len(m))
	for _, err := range m {
		msgs = append(msgs, err.Error())
	}
	return strings.Join(msgs, "; ")
}

func (m BlockCompanyRequestMultiError) AllErrors() []error { return m }

type BlockCompanyRequestValidationError struct {
	field  string
	reason string
	cause  error
	key    bool
}

func (e BlockCompanyRequestValidationError) Field() string { return e.field }

func (e BlockCompanyRequestValidationError) Reason() string { return e.reason }

func (e BlockCompanyRequestValidationError) Cause() error { return e.cause }

func (e BlockCompanyRequestValidationError) Key() bool { return e.key }

func (e BlockCompanyRequestValidationError) ErrorName() string {
	return "BlockCompanyRequestValidationError"
}

func (e BlockCompanyRequestValidationError) Error() string {
	cause := ""
	if e.cause != nil {
		cause = fmt.Sprintf(" | caused by: %v", e.cause)
	}

	key := ""
	if e.key {
		key = "key for "
	}

	return fmt.Sprintf(
		"invalid %sBlockCompanyRequest.%s: %s%s",
		key,
		e.field,
		e.reason,
		cause)
}

var _ error = BlockCompanyRequestValidationError{}

var _ interface {
	Field() string
	Reason() string
	Key() bool
	Cause() error
	ErrorName() string
} = BlockCompanyRequestValidationError{}

var _BlockCompanyRequest_Reason_Pattern = regexp.MustCompile("\\S")

func (m *BlockCompanyResponse) Validate() error {
	return m.validate(false)
}

func (m *BlockCompanyResponse) ValidateAll() error {
	return m.validate(true)
}

func (m *BlockCompanyResponse) validate(all bool) error {
	if m == nil {
		return nil
	}

	var errors []error

	if all {
		switch v := interface{}(m.GetCompany()).(type) {
		case interface{ ValidateAll() error }:
			if err := v.ValidateAll(); err != nil {
				errors = append(errors, BlockCompanyResponseValidationError{
					field:  "Company",
					reason: "embedded message failed validation",
					cause:  err,
				})
			}
		case interface{ Validate() error }:
			if err := v.Validate(); err != nil {
				errors = append(errors, BlockCompanyResponseValidationError{
					field:  "Company",
					reason: "embedded message failed validation",
					cause:  err,
				})
			}
		}
	} else if v, ok := interface{}(m.GetCompany()).(interface{ Validate() error }); ok {
		if err := v.Validate(); err != nil {
			return BlockCompanyResponseValidationError{
				field:  "Company",
				reason: "embedded message failed validation",
				cause:  err,
			}
		}
	}

	if len(errors) > 0 {
		return BlockCompanyResponseMultiError(errors)
	}

	return nil
}

type BlockCompanyResponseMultiError []error

func (m BlockCompanyResponseMultiError) Error() string {
	msgs := make([]string, 0, len(m))
	for _, err := range m {
		msgs = append(msgs, err.Error())
	}
	return strings.Join(msgs, "; ")
}

func (m BlockCompanyResponseMultiError) AllErrors() []error { return m }

type BlockCompanyResponseValidationError struct {
	field  string
	reason string
	cause  error
	key    bool
}

func (e BlockCompanyResponseValidationError) Field() string { return e.field }

func (e BlockCompanyResponseValidationError) Reason() string { return e.reason }

func (e BlockCompanyResponseValidationError) Cause() error { return e.cause }

func (e BlockCompanyResponseValidationError) Key() bool { return e.key }

func (e BlockCompanyResponseValidationError) ErrorName() string {
	return "BlockCompanyResponseValidationError"
}

func (e BlockCompanyResponseValidationError) Error() string {
	cause := ""
	if e.cause != nil {
		cause = fmt.Sprintf(" | caused by: %v", e.cause)
	}

	key := ""
	if e.key {
		key = "key for "
	}

	return fmt.Sprintf(
		"invalid %sBlockCompanyResponse.%s: %s%s",
		key,
		e.field,
		e.reason,
		cause)
}

var _ error = BlockCompanyResponseValidationError{}

var _ interface {
	Field() string
	Reason() string
	Key() bool
	Cause() error
	ErrorName() string
} = BlockCompanyResponseValidationError{}

func (m *UnblockCompanyRequest) Validate() error {
	return m.validate(false)
}

func (m *UnblockCompanyRequest) ValidateAll() error {
	return m.validate(true)
}

func (m *UnblockCompanyRequest) validate(all bool) error {
	if m == nil {
		return nil
	}

	var errors []error

	if err := m._validateUuid(m.GetCompanyId()); err != nil {
		err = UnblockCompanyRequestValidationError{
			field:  "CompanyId",
			reason: "value must be a valid UUID",
			cause:  err,
		}
		if !all {
			return err
		}
		errors = append(errors, err)
	}

	if m.GetExpectedVersion() <= 0 {
		err := UnblockCompanyRequestValidationError{
			field:  "ExpectedVersion",
			reason: "value must be greater than 0",
		}
		if !all {
			return err
		}
		errors = append(errors, err)
	}

	if len(errors) > 0 {
		return UnblockCompanyRequestMultiError(errors)
	}

	return nil
}

func (m *UnblockCompanyRequest) _validateUuid(uuid string) error {
	if matched := _company_service_uuidPattern.MatchString(uuid); !matched {
		return errors.New("invalid uuid format")
	}

	return nil
}

type UnblockCompanyRequestMultiError []error

func (m UnblockCompanyRequestMultiError) Error() string {
	msgs := make([]string, 0, len(m))
	for _, err := range m {
		msgs = append(msgs, err.Error())
	}
	return strings.Join(msgs, "; ")
}

func (m UnblockCompanyRequestMultiError) AllErrors() []error { return m }

type UnblockCompanyRequestValidationError struct {
	field  string
	reason string
	cause  error
	key    bool
}

func (e UnblockCompanyRequestValidationError) Field() string { return e.field }

func (e UnblockCompanyRequestValidationError) Reason() string { return e.reason }

func (e UnblockCompanyRequestValidationError) Cause() error { return e.cause }

func (e UnblockCompanyRequestValidationError) Key() bool { return e.key }

func (e UnblockCompanyRequestValidationError) ErrorName() string {
	return "UnblockCompanyRequestValidationError"
}

func (e UnblockCompanyRequestValidationError) Error() string {
	cause := ""
	if e.cause != nil {
		cause = fmt.Sprintf(" | caused by: %v", e.cause)
	}

	key := ""
	if e.key {
		key = "key for "
	}

	return fmt.Sprintf(
		"invalid %sUnblockCompanyRequest.%s: %s%s",
		key,
		e.field,
		e.reason,
		cause)
}

var _ error = UnblockCompanyRequestValidationError{}

var _ interface {
	Field() string
	Reason() string
	Key() bool
	Cause() error
	ErrorName() string
} = UnblockCompanyRequestValidationError{}

func (m *UnblockCompanyResponse) Validate() error {
	return m.validate(false)
}

func (m *UnblockCompanyResponse) ValidateAll() error {
	return m.validate(true)
}

func (m *UnblockCompanyResponse) validate(all bool) error {
	if m == nil {
		return nil
	}

	var errors []error

	if all {
		switch v := interface{}(m.GetCompany()).(type) {
		case interface{ ValidateAll() error }:
			if err := v.ValidateAll(); err != nil {
				errors = append(errors, UnblockCompanyResponseValidationError{
					field:  "Company",
					reason: "embedded message failed validation",
					cause:  err,
				})
			}
		case interface{ Validate() error }:
			if err := v.Validate(); err != nil {
				errors = append(errors, UnblockCompanyResponseValidationError{
					field:  "Company",
					reason: "embedded message failed validation",
					cause:  err,
				})
			}
		}
	} else if v, ok := interface{}(m.GetCompany()).(interface{ Validate() error }); ok {
		if err := v.Validate(); err != nil {
			return UnblockCompanyResponseValidationError{
				field:  "Company",
				reason: "embedded message failed validation",
				cause:  err,
			}
		}
	}

	if len(errors) > 0 {
		return UnblockCompanyResponseMultiError(errors)
	}

	return nil
}

type UnblockCompanyResponseMultiError []error

func (m UnblockCompanyResponseMultiError) Error() string {
	msgs := make([]string, 0, len(m))
	for _, err := range m {
		msgs = append(msgs, err.Error())
	}
	return strings.Join(msgs, "; ")
}

func (m UnblockCompanyResponseMultiError) AllErrors() []error { return m }

type UnblockCompanyResponseValidationError struct {
	field  string
	reason string
	cause  error
	key    bool
}

func (e UnblockCompanyResponseValidationError) Field() string { return e.field }

func (e UnblockCompanyResponseValidationError) Reason() string { return e.reason }

func (e UnblockCompanyResponseValidationError) Cause() error { return e.cause }

func (e UnblockCompanyResponseValidationError) Key() bool { return e.key }

func (e UnblockCompanyResponseValidationError) ErrorName() string {
	return "UnblockCompanyResponseValidationError"
}

func (e UnblockCompanyResponseValidationError) Error() string {
	cause := ""
	if e.cause != nil {
		cause = fmt.Sprintf(" | caused by: %v", e.cause)
	}

	key := ""
	if e.key {
		key = "key for "
	}

	return fmt.Sprintf(
		"invalid %sUnblockCompanyResponse.%s: %s%s",
		key,
		e.field,
		e.reason,
		cause)
}

var _ error = UnblockCompanyResponseValidationError{}

var _ interface {
	Field() string
	Reason() string
	Key() bool
	Cause() error
	ErrorName() string
} = UnblockCompanyResponseValidationError{}

func (m *GetVerificationRequestRequest) Validate() error {
	return m.validate(false)
}

func (m *GetVerificationRequestRequest) ValidateAll() error {
	return m.validate(true)
}

func (m *GetVerificationRequestRequest) validate(all bool) error {
	if m == nil {
		return nil
	}

	var errors []error

	if err := m._validateUuid(m.GetCompanyId()); err != nil {
		err = GetVerificationRequestRequestValidationError{
			field:  "CompanyId",
			reason: "value must be a valid UUID",
			cause:  err,
		}
		if !all {
			return err
		}
		errors = append(errors, err)
	}

	if err := m._validateUuid(m.GetVerificationRequestId()); err != nil {
		err = GetVerificationRequestRequestValidationError{
			field:  "VerificationRequestId",
			reason: "value must be a valid UUID",
			cause:  err,
		}
		if !all {
			return err
		}
		errors = append(errors, err)
	}

	if len(errors) > 0 {
		return GetVerificationRequestRequestMultiError(errors)
	}

	return nil
}

func (m *GetVerificationRequestRequest) _validateUuid(uuid string) error {
	if matched := _company_service_uuidPattern.MatchString(uuid); !matched {
		return errors.New("invalid uuid format")
	}

	return nil
}

type GetVerificationRequestRequestMultiError []error

func (m GetVerificationRequestRequestMultiError) Error() string {
	msgs := make([]string, 0, len(m))
	for _, err := range m {
		msgs = append(msgs, err.Error())
	}
	return strings.Join(msgs, "; ")
}

func (m GetVerificationRequestRequestMultiError) AllErrors() []error { return m }

type GetVerificationRequestRequestValidationError struct {
	field  string
	reason string
	cause  error
	key    bool
}

func (e GetVerificationRequestRequestValidationError) Field() string { return e.field }

func (e GetVerificationRequestRequestValidationError) Reason() string { return e.reason }

func (e GetVerificationRequestRequestValidationError) Cause() error { return e.cause }

func (e GetVerificationRequestRequestValidationError) Key() bool { return e.key }

func (e GetVerificationRequestRequestValidationError) ErrorName() string {
	return "GetVerificationRequestRequestValidationError"
}

func (e GetVerificationRequestRequestValidationError) Error() string {
	cause := ""
	if e.cause != nil {
		cause = fmt.Sprintf(" | caused by: %v", e.cause)
	}

	key := ""
	if e.key {
		key = "key for "
	}

	return fmt.Sprintf(
		"invalid %sGetVerificationRequestRequest.%s: %s%s",
		key,
		e.field,
		e.reason,
		cause)
}

var _ error = GetVerificationRequestRequestValidationError{}

var _ interface {
	Field() string
	Reason() string
	Key() bool
	Cause() error
	ErrorName() string
} = GetVerificationRequestRequestValidationError{}

func (m *GetVerificationRequestResponse) Validate() error {
	return m.validate(false)
}

func (m *GetVerificationRequestResponse) ValidateAll() error {
	return m.validate(true)
}

func (m *GetVerificationRequestResponse) validate(all bool) error {
	if m == nil {
		return nil
	}

	var errors []error

	if all {
		switch v := interface{}(m.GetVerificationRequest()).(type) {
		case interface{ ValidateAll() error }:
			if err := v.ValidateAll(); err != nil {
				errors = append(errors, GetVerificationRequestResponseValidationError{
					field:  "VerificationRequest",
					reason: "embedded message failed validation",
					cause:  err,
				})
			}
		case interface{ Validate() error }:
			if err := v.Validate(); err != nil {
				errors = append(errors, GetVerificationRequestResponseValidationError{
					field:  "VerificationRequest",
					reason: "embedded message failed validation",
					cause:  err,
				})
			}
		}
	} else if v, ok := interface{}(m.GetVerificationRequest()).(interface{ Validate() error }); ok {
		if err := v.Validate(); err != nil {
			return GetVerificationRequestResponseValidationError{
				field:  "VerificationRequest",
				reason: "embedded message failed validation",
				cause:  err,
			}
		}
	}

	if len(errors) > 0 {
		return GetVerificationRequestResponseMultiError(errors)
	}

	return nil
}

type GetVerificationRequestResponseMultiError []error

func (m GetVerificationRequestResponseMultiError) Error() string {
	msgs := make([]string, 0, len(m))
	for _, err := range m {
		msgs = append(msgs, err.Error())
	}
	return strings.Join(msgs, "; ")
}

func (m GetVerificationRequestResponseMultiError) AllErrors() []error { return m }

type GetVerificationRequestResponseValidationError struct {
	field  string
	reason string
	cause  error
	key    bool
}

func (e GetVerificationRequestResponseValidationError) Field() string { return e.field }

func (e GetVerificationRequestResponseValidationError) Reason() string { return e.reason }

func (e GetVerificationRequestResponseValidationError) Cause() error { return e.cause }

func (e GetVerificationRequestResponseValidationError) Key() bool { return e.key }

func (e GetVerificationRequestResponseValidationError) ErrorName() string {
	return "GetVerificationRequestResponseValidationError"
}

func (e GetVerificationRequestResponseValidationError) Error() string {
	cause := ""
	if e.cause != nil {
		cause = fmt.Sprintf(" | caused by: %v", e.cause)
	}

	key := ""
	if e.key {
		key = "key for "
	}

	return fmt.Sprintf(
		"invalid %sGetVerificationRequestResponse.%s: %s%s",
		key,
		e.field,
		e.reason,
		cause)
}

var _ error = GetVerificationRequestResponseValidationError{}

var _ interface {
	Field() string
	Reason() string
	Key() bool
	Cause() error
	ErrorName() string
} = GetVerificationRequestResponseValidationError{}

func (m *ListVerificationRequestsRequest) Validate() error {
	return m.validate(false)
}

func (m *ListVerificationRequestsRequest) ValidateAll() error {
	return m.validate(true)
}

func (m *ListVerificationRequestsRequest) validate(all bool) error {
	if m == nil {
		return nil
	}

	var errors []error

	if err := m._validateUuid(m.GetCompanyId()); err != nil {
		err = ListVerificationRequestsRequestValidationError{
			field:  "CompanyId",
			reason: "value must be a valid UUID",
			cause:  err,
		}
		if !all {
			return err
		}
		errors = append(errors, err)
	}

	if len(m.GetStatuses()) < 1 {
		err := ListVerificationRequestsRequestValidationError{
			field:  "Statuses",
			reason: "value must contain at least 1 item(s)",
		}
		if !all {
			return err
		}
		errors = append(errors, err)
	}

	_ListVerificationRequestsRequest_Statuses_Unique := make(map[VerificationRequestStatus]struct{}, len(m.GetStatuses()))

	for idx, item := range m.GetStatuses() {
		_, _ = idx, item

		if _, exists := _ListVerificationRequestsRequest_Statuses_Unique[item]; exists {
			err := ListVerificationRequestsRequestValidationError{
				field:  fmt.Sprintf("Statuses[%v]", idx),
				reason: "repeated value must contain unique items",
			}
			if !all {
				return err
			}
			errors = append(errors, err)
		} else {
			_ListVerificationRequestsRequest_Statuses_Unique[item] = struct{}{}
		}

		if _, ok := _ListVerificationRequestsRequest_Statuses_NotInLookup[item]; ok {
			err := ListVerificationRequestsRequestValidationError{
				field:  fmt.Sprintf("Statuses[%v]", idx),
				reason: "value must not be in list [0]",
			}
			if !all {
				return err
			}
			errors = append(errors, err)
		}

		if _, ok := VerificationRequestStatus_name[int32(item)]; !ok {
			err := ListVerificationRequestsRequestValidationError{
				field:  fmt.Sprintf("Statuses[%v]", idx),
				reason: "value must be one of the defined enum values",
			}
			if !all {
				return err
			}
			errors = append(errors, err)
		}

	}

	if val := m.GetPageSize(); val < 1 || val > 100 {
		err := ListVerificationRequestsRequestValidationError{
			field:  "PageSize",
			reason: "value must be inside range [1, 100]",
		}
		if !all {
			return err
		}
		errors = append(errors, err)
	}

	if len(errors) > 0 {
		return ListVerificationRequestsRequestMultiError(errors)
	}

	return nil
}

func (m *ListVerificationRequestsRequest) _validateUuid(uuid string) error {
	if matched := _company_service_uuidPattern.MatchString(uuid); !matched {
		return errors.New("invalid uuid format")
	}

	return nil
}

type ListVerificationRequestsRequestMultiError []error

func (m ListVerificationRequestsRequestMultiError) Error() string {
	msgs := make([]string, 0, len(m))
	for _, err := range m {
		msgs = append(msgs, err.Error())
	}
	return strings.Join(msgs, "; ")
}

func (m ListVerificationRequestsRequestMultiError) AllErrors() []error { return m }

type ListVerificationRequestsRequestValidationError struct {
	field  string
	reason string
	cause  error
	key    bool
}

func (e ListVerificationRequestsRequestValidationError) Field() string { return e.field }

func (e ListVerificationRequestsRequestValidationError) Reason() string { return e.reason }

func (e ListVerificationRequestsRequestValidationError) Cause() error { return e.cause }

func (e ListVerificationRequestsRequestValidationError) Key() bool { return e.key }

func (e ListVerificationRequestsRequestValidationError) ErrorName() string {
	return "ListVerificationRequestsRequestValidationError"
}

func (e ListVerificationRequestsRequestValidationError) Error() string {
	cause := ""
	if e.cause != nil {
		cause = fmt.Sprintf(" | caused by: %v", e.cause)
	}

	key := ""
	if e.key {
		key = "key for "
	}

	return fmt.Sprintf(
		"invalid %sListVerificationRequestsRequest.%s: %s%s",
		key,
		e.field,
		e.reason,
		cause)
}

var _ error = ListVerificationRequestsRequestValidationError{}

var _ interface {
	Field() string
	Reason() string
	Key() bool
	Cause() error
	ErrorName() string
} = ListVerificationRequestsRequestValidationError{}

var _ListVerificationRequestsRequest_Statuses_NotInLookup = map[VerificationRequestStatus]struct{}{
	0: {},
}

func (m *ListVerificationRequestsResponse) Validate() error {
	return m.validate(false)
}

func (m *ListVerificationRequestsResponse) ValidateAll() error {
	return m.validate(true)
}

func (m *ListVerificationRequestsResponse) validate(all bool) error {
	if m == nil {
		return nil
	}

	var errors []error

	for idx, item := range m.GetVerificationRequests() {
		_, _ = idx, item

		if all {
			switch v := interface{}(item).(type) {
			case interface{ ValidateAll() error }:
				if err := v.ValidateAll(); err != nil {
					errors = append(errors, ListVerificationRequestsResponseValidationError{
						field:  fmt.Sprintf("VerificationRequests[%v]", idx),
						reason: "embedded message failed validation",
						cause:  err,
					})
				}
			case interface{ Validate() error }:
				if err := v.Validate(); err != nil {
					errors = append(errors, ListVerificationRequestsResponseValidationError{
						field:  fmt.Sprintf("VerificationRequests[%v]", idx),
						reason: "embedded message failed validation",
						cause:  err,
					})
				}
			}
		} else if v, ok := interface{}(item).(interface{ Validate() error }); ok {
			if err := v.Validate(); err != nil {
				return ListVerificationRequestsResponseValidationError{
					field:  fmt.Sprintf("VerificationRequests[%v]", idx),
					reason: "embedded message failed validation",
					cause:  err,
				}
			}
		}

	}

	if len(errors) > 0 {
		return ListVerificationRequestsResponseMultiError(errors)
	}

	return nil
}

type ListVerificationRequestsResponseMultiError []error

func (m ListVerificationRequestsResponseMultiError) Error() string {
	msgs := make([]string, 0, len(m))
	for _, err := range m {
		msgs = append(msgs, err.Error())
	}
	return strings.Join(msgs, "; ")
}

func (m ListVerificationRequestsResponseMultiError) AllErrors() []error { return m }

type ListVerificationRequestsResponseValidationError struct {
	field  string
	reason string
	cause  error
	key    bool
}

func (e ListVerificationRequestsResponseValidationError) Field() string { return e.field }

func (e ListVerificationRequestsResponseValidationError) Reason() string { return e.reason }

func (e ListVerificationRequestsResponseValidationError) Cause() error { return e.cause }

func (e ListVerificationRequestsResponseValidationError) Key() bool { return e.key }

func (e ListVerificationRequestsResponseValidationError) ErrorName() string {
	return "ListVerificationRequestsResponseValidationError"
}

func (e ListVerificationRequestsResponseValidationError) Error() string {
	cause := ""
	if e.cause != nil {
		cause = fmt.Sprintf(" | caused by: %v", e.cause)
	}

	key := ""
	if e.key {
		key = "key for "
	}

	return fmt.Sprintf(
		"invalid %sListVerificationRequestsResponse.%s: %s%s",
		key,
		e.field,
		e.reason,
		cause)
}

var _ error = ListVerificationRequestsResponseValidationError{}

var _ interface {
	Field() string
	Reason() string
	Key() bool
	Cause() error
	ErrorName() string
} = ListVerificationRequestsResponseValidationError{}
