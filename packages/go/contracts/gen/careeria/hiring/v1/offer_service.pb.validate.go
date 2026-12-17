// Code generated. DO NOT EDIT.

package hiringv1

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

var _offer_service_uuidPattern = regexp.MustCompile("^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$")

func (m *CreateOfferRequest) Validate() error {
	return m.validate(false)
}

func (m *CreateOfferRequest) ValidateAll() error {
	return m.validate(true)
}

func (m *CreateOfferRequest) validate(all bool) error {
	if m == nil {
		return nil
	}

	var errors []error

	if err := m._validateUuid(m.GetApplicationId()); err != nil {
		err = CreateOfferRequestValidationError{
			field:  "ApplicationId",
			reason: "value must be a valid UUID",
			cause:  err,
		}
		if !all {
			return err
		}
		errors = append(errors, err)
	}

	if m.GetExpectedApplicationVersion() <= 0 {
		err := CreateOfferRequestValidationError{
			field:  "ExpectedApplicationVersion",
			reason: "value must be greater than 0",
		}
		if !all {
			return err
		}
		errors = append(errors, err)
	}

	if m.GetCompensation() <= 0 {
		err := CreateOfferRequestValidationError{
			field:  "Compensation",
			reason: "value must be greater than 0",
		}
		if !all {
			return err
		}
		errors = append(errors, err)
	}

	if !_CreateOfferRequest_Currency_Pattern.MatchString(m.GetCurrency()) {
		err := CreateOfferRequestValidationError{
			field:  "Currency",
			reason: "value does not match regex pattern \"^[A-Z]{3}$\"",
		}
		if !all {
			return err
		}
		errors = append(errors, err)
	}

	if utf8.RuneCountInString(m.GetGrade()) < 1 {
		err := CreateOfferRequestValidationError{
			field:  "Grade",
			reason: "value length must be at least 1 runes",
		}
		if !all {
			return err
		}
		errors = append(errors, err)
	}

	if m.GetExpiresAt() == nil {
		err := CreateOfferRequestValidationError{
			field:  "ExpiresAt",
			reason: "value is required",
		}
		if !all {
			return err
		}
		errors = append(errors, err)
	}

	if len(errors) > 0 {
		return CreateOfferRequestMultiError(errors)
	}

	return nil
}

func (m *CreateOfferRequest) _validateUuid(uuid string) error {
	if matched := _offer_service_uuidPattern.MatchString(uuid); !matched {
		return errors.New("invalid uuid format")
	}

	return nil
}

type CreateOfferRequestMultiError []error

func (m CreateOfferRequestMultiError) Error() string {
	msgs := make([]string, 0, len(m))
	for _, err := range m {
		msgs = append(msgs, err.Error())
	}
	return strings.Join(msgs, "; ")
}

func (m CreateOfferRequestMultiError) AllErrors() []error { return m }

type CreateOfferRequestValidationError struct {
	field  string
	reason string
	cause  error
	key    bool
}

func (e CreateOfferRequestValidationError) Field() string { return e.field }

func (e CreateOfferRequestValidationError) Reason() string { return e.reason }

func (e CreateOfferRequestValidationError) Cause() error { return e.cause }

func (e CreateOfferRequestValidationError) Key() bool { return e.key }

func (e CreateOfferRequestValidationError) ErrorName() string {
	return "CreateOfferRequestValidationError"
}

func (e CreateOfferRequestValidationError) Error() string {
	cause := ""
	if e.cause != nil {
		cause = fmt.Sprintf(" | caused by: %v", e.cause)
	}

	key := ""
	if e.key {
		key = "key for "
	}

	return fmt.Sprintf(
		"invalid %sCreateOfferRequest.%s: %s%s",
		key,
		e.field,
		e.reason,
		cause)
}

var _ error = CreateOfferRequestValidationError{}

var _ interface {
	Field() string
	Reason() string
	Key() bool
	Cause() error
	ErrorName() string
} = CreateOfferRequestValidationError{}

var _CreateOfferRequest_Currency_Pattern = regexp.MustCompile("^[A-Z]{3}$")

func (m *CreateOfferResponse) Validate() error {
	return m.validate(false)
}

func (m *CreateOfferResponse) ValidateAll() error {
	return m.validate(true)
}

func (m *CreateOfferResponse) validate(all bool) error {
	if m == nil {
		return nil
	}

	var errors []error

	if len(errors) > 0 {
		return CreateOfferResponseMultiError(errors)
	}

	return nil
}

type CreateOfferResponseMultiError []error

func (m CreateOfferResponseMultiError) Error() string {
	msgs := make([]string, 0, len(m))
	for _, err := range m {
		msgs = append(msgs, err.Error())
	}
	return strings.Join(msgs, "; ")
}

func (m CreateOfferResponseMultiError) AllErrors() []error { return m }

type CreateOfferResponseValidationError struct {
	field  string
	reason string
	cause  error
	key    bool
}

func (e CreateOfferResponseValidationError) Field() string { return e.field }

func (e CreateOfferResponseValidationError) Reason() string { return e.reason }

func (e CreateOfferResponseValidationError) Cause() error { return e.cause }

func (e CreateOfferResponseValidationError) Key() bool { return e.key }

func (e CreateOfferResponseValidationError) ErrorName() string {
	return "CreateOfferResponseValidationError"
}

func (e CreateOfferResponseValidationError) Error() string {
	cause := ""
	if e.cause != nil {
		cause = fmt.Sprintf(" | caused by: %v", e.cause)
	}

	key := ""
	if e.key {
		key = "key for "
	}

	return fmt.Sprintf(
		"invalid %sCreateOfferResponse.%s: %s%s",
		key,
		e.field,
		e.reason,
		cause)
}

var _ error = CreateOfferResponseValidationError{}

var _ interface {
	Field() string
	Reason() string
	Key() bool
	Cause() error
	ErrorName() string
} = CreateOfferResponseValidationError{}

func (m *SendOfferRequest) Validate() error {
	return m.validate(false)
}

func (m *SendOfferRequest) ValidateAll() error {
	return m.validate(true)
}

func (m *SendOfferRequest) validate(all bool) error {
	if m == nil {
		return nil
	}

	var errors []error

	if err := m._validateUuid(m.GetOfferId()); err != nil {
		err = SendOfferRequestValidationError{
			field:  "OfferId",
			reason: "value must be a valid UUID",
			cause:  err,
		}
		if !all {
			return err
		}
		errors = append(errors, err)
	}

	if m.GetExpectedVersion() <= 0 {
		err := SendOfferRequestValidationError{
			field:  "ExpectedVersion",
			reason: "value must be greater than 0",
		}
		if !all {
			return err
		}
		errors = append(errors, err)
	}

	if len(errors) > 0 {
		return SendOfferRequestMultiError(errors)
	}

	return nil
}

func (m *SendOfferRequest) _validateUuid(uuid string) error {
	if matched := _offer_service_uuidPattern.MatchString(uuid); !matched {
		return errors.New("invalid uuid format")
	}

	return nil
}

type SendOfferRequestMultiError []error

func (m SendOfferRequestMultiError) Error() string {
	msgs := make([]string, 0, len(m))
	for _, err := range m {
		msgs = append(msgs, err.Error())
	}
	return strings.Join(msgs, "; ")
}

func (m SendOfferRequestMultiError) AllErrors() []error { return m }

type SendOfferRequestValidationError struct {
	field  string
	reason string
	cause  error
	key    bool
}

func (e SendOfferRequestValidationError) Field() string { return e.field }

func (e SendOfferRequestValidationError) Reason() string { return e.reason }

func (e SendOfferRequestValidationError) Cause() error { return e.cause }

func (e SendOfferRequestValidationError) Key() bool { return e.key }

func (e SendOfferRequestValidationError) ErrorName() string { return "SendOfferRequestValidationError" }

func (e SendOfferRequestValidationError) Error() string {
	cause := ""
	if e.cause != nil {
		cause = fmt.Sprintf(" | caused by: %v", e.cause)
	}

	key := ""
	if e.key {
		key = "key for "
	}

	return fmt.Sprintf(
		"invalid %sSendOfferRequest.%s: %s%s",
		key,
		e.field,
		e.reason,
		cause)
}

var _ error = SendOfferRequestValidationError{}

var _ interface {
	Field() string
	Reason() string
	Key() bool
	Cause() error
	ErrorName() string
} = SendOfferRequestValidationError{}

func (m *SendOfferResponse) Validate() error {
	return m.validate(false)
}

func (m *SendOfferResponse) ValidateAll() error {
	return m.validate(true)
}

func (m *SendOfferResponse) validate(all bool) error {
	if m == nil {
		return nil
	}

	var errors []error

	if len(errors) > 0 {
		return SendOfferResponseMultiError(errors)
	}

	return nil
}

type SendOfferResponseMultiError []error

func (m SendOfferResponseMultiError) Error() string {
	msgs := make([]string, 0, len(m))
	for _, err := range m {
		msgs = append(msgs, err.Error())
	}
	return strings.Join(msgs, "; ")
}

func (m SendOfferResponseMultiError) AllErrors() []error { return m }

type SendOfferResponseValidationError struct {
	field  string
	reason string
	cause  error
	key    bool
}

func (e SendOfferResponseValidationError) Field() string { return e.field }

func (e SendOfferResponseValidationError) Reason() string { return e.reason }

func (e SendOfferResponseValidationError) Cause() error { return e.cause }

func (e SendOfferResponseValidationError) Key() bool { return e.key }

func (e SendOfferResponseValidationError) ErrorName() string {
	return "SendOfferResponseValidationError"
}

func (e SendOfferResponseValidationError) Error() string {
	cause := ""
	if e.cause != nil {
		cause = fmt.Sprintf(" | caused by: %v", e.cause)
	}

	key := ""
	if e.key {
		key = "key for "
	}

	return fmt.Sprintf(
		"invalid %sSendOfferResponse.%s: %s%s",
		key,
		e.field,
		e.reason,
		cause)
}

var _ error = SendOfferResponseValidationError{}

var _ interface {
	Field() string
	Reason() string
	Key() bool
	Cause() error
	ErrorName() string
} = SendOfferResponseValidationError{}

func (m *AcceptOfferRequest) Validate() error {
	return m.validate(false)
}

func (m *AcceptOfferRequest) ValidateAll() error {
	return m.validate(true)
}

func (m *AcceptOfferRequest) validate(all bool) error {
	if m == nil {
		return nil
	}

	var errors []error

	if err := m._validateUuid(m.GetOfferId()); err != nil {
		err = AcceptOfferRequestValidationError{
			field:  "OfferId",
			reason: "value must be a valid UUID",
			cause:  err,
		}
		if !all {
			return err
		}
		errors = append(errors, err)
	}

	if m.GetExpectedVersion() <= 0 {
		err := AcceptOfferRequestValidationError{
			field:  "ExpectedVersion",
			reason: "value must be greater than 0",
		}
		if !all {
			return err
		}
		errors = append(errors, err)
	}

	if m.GetExpectedApplicationVersion() <= 0 {
		err := AcceptOfferRequestValidationError{
			field:  "ExpectedApplicationVersion",
			reason: "value must be greater than 0",
		}
		if !all {
			return err
		}
		errors = append(errors, err)
	}

	if len(errors) > 0 {
		return AcceptOfferRequestMultiError(errors)
	}

	return nil
}

func (m *AcceptOfferRequest) _validateUuid(uuid string) error {
	if matched := _offer_service_uuidPattern.MatchString(uuid); !matched {
		return errors.New("invalid uuid format")
	}

	return nil
}

type AcceptOfferRequestMultiError []error

func (m AcceptOfferRequestMultiError) Error() string {
	msgs := make([]string, 0, len(m))
	for _, err := range m {
		msgs = append(msgs, err.Error())
	}
	return strings.Join(msgs, "; ")
}

func (m AcceptOfferRequestMultiError) AllErrors() []error { return m }

type AcceptOfferRequestValidationError struct {
	field  string
	reason string
	cause  error
	key    bool
}

func (e AcceptOfferRequestValidationError) Field() string { return e.field }

func (e AcceptOfferRequestValidationError) Reason() string { return e.reason }

func (e AcceptOfferRequestValidationError) Cause() error { return e.cause }

func (e AcceptOfferRequestValidationError) Key() bool { return e.key }

func (e AcceptOfferRequestValidationError) ErrorName() string {
	return "AcceptOfferRequestValidationError"
}

func (e AcceptOfferRequestValidationError) Error() string {
	cause := ""
	if e.cause != nil {
		cause = fmt.Sprintf(" | caused by: %v", e.cause)
	}

	key := ""
	if e.key {
		key = "key for "
	}

	return fmt.Sprintf(
		"invalid %sAcceptOfferRequest.%s: %s%s",
		key,
		e.field,
		e.reason,
		cause)
}

var _ error = AcceptOfferRequestValidationError{}

var _ interface {
	Field() string
	Reason() string
	Key() bool
	Cause() error
	ErrorName() string
} = AcceptOfferRequestValidationError{}

func (m *AcceptOfferResponse) Validate() error {
	return m.validate(false)
}

func (m *AcceptOfferResponse) ValidateAll() error {
	return m.validate(true)
}

func (m *AcceptOfferResponse) validate(all bool) error {
	if m == nil {
		return nil
	}

	var errors []error

	if len(errors) > 0 {
		return AcceptOfferResponseMultiError(errors)
	}

	return nil
}

type AcceptOfferResponseMultiError []error

func (m AcceptOfferResponseMultiError) Error() string {
	msgs := make([]string, 0, len(m))
	for _, err := range m {
		msgs = append(msgs, err.Error())
	}
	return strings.Join(msgs, "; ")
}

func (m AcceptOfferResponseMultiError) AllErrors() []error { return m }

type AcceptOfferResponseValidationError struct {
	field  string
	reason string
	cause  error
	key    bool
}

func (e AcceptOfferResponseValidationError) Field() string { return e.field }

func (e AcceptOfferResponseValidationError) Reason() string { return e.reason }

func (e AcceptOfferResponseValidationError) Cause() error { return e.cause }

func (e AcceptOfferResponseValidationError) Key() bool { return e.key }

func (e AcceptOfferResponseValidationError) ErrorName() string {
	return "AcceptOfferResponseValidationError"
}

func (e AcceptOfferResponseValidationError) Error() string {
	cause := ""
	if e.cause != nil {
		cause = fmt.Sprintf(" | caused by: %v", e.cause)
	}

	key := ""
	if e.key {
		key = "key for "
	}

	return fmt.Sprintf(
		"invalid %sAcceptOfferResponse.%s: %s%s",
		key,
		e.field,
		e.reason,
		cause)
}

var _ error = AcceptOfferResponseValidationError{}

var _ interface {
	Field() string
	Reason() string
	Key() bool
	Cause() error
	ErrorName() string
} = AcceptOfferResponseValidationError{}

func (m *DeclineOfferRequest) Validate() error {
	return m.validate(false)
}

func (m *DeclineOfferRequest) ValidateAll() error {
	return m.validate(true)
}

func (m *DeclineOfferRequest) validate(all bool) error {
	if m == nil {
		return nil
	}

	var errors []error

	if err := m._validateUuid(m.GetOfferId()); err != nil {
		err = DeclineOfferRequestValidationError{
			field:  "OfferId",
			reason: "value must be a valid UUID",
			cause:  err,
		}
		if !all {
			return err
		}
		errors = append(errors, err)
	}

	if m.GetExpectedVersion() <= 0 {
		err := DeclineOfferRequestValidationError{
			field:  "ExpectedVersion",
			reason: "value must be greater than 0",
		}
		if !all {
			return err
		}
		errors = append(errors, err)
	}

	if m.GetExpectedApplicationVersion() <= 0 {
		err := DeclineOfferRequestValidationError{
			field:  "ExpectedApplicationVersion",
			reason: "value must be greater than 0",
		}
		if !all {
			return err
		}
		errors = append(errors, err)
	}

	if len(errors) > 0 {
		return DeclineOfferRequestMultiError(errors)
	}

	return nil
}

func (m *DeclineOfferRequest) _validateUuid(uuid string) error {
	if matched := _offer_service_uuidPattern.MatchString(uuid); !matched {
		return errors.New("invalid uuid format")
	}

	return nil
}

type DeclineOfferRequestMultiError []error

func (m DeclineOfferRequestMultiError) Error() string {
	msgs := make([]string, 0, len(m))
	for _, err := range m {
		msgs = append(msgs, err.Error())
	}
	return strings.Join(msgs, "; ")
}

func (m DeclineOfferRequestMultiError) AllErrors() []error { return m }

type DeclineOfferRequestValidationError struct {
	field  string
	reason string
	cause  error
	key    bool
}

func (e DeclineOfferRequestValidationError) Field() string { return e.field }

func (e DeclineOfferRequestValidationError) Reason() string { return e.reason }

func (e DeclineOfferRequestValidationError) Cause() error { return e.cause }

func (e DeclineOfferRequestValidationError) Key() bool { return e.key }

func (e DeclineOfferRequestValidationError) ErrorName() string {
	return "DeclineOfferRequestValidationError"
}

func (e DeclineOfferRequestValidationError) Error() string {
	cause := ""
	if e.cause != nil {
		cause = fmt.Sprintf(" | caused by: %v", e.cause)
	}

	key := ""
	if e.key {
		key = "key for "
	}

	return fmt.Sprintf(
		"invalid %sDeclineOfferRequest.%s: %s%s",
		key,
		e.field,
		e.reason,
		cause)
}

var _ error = DeclineOfferRequestValidationError{}

var _ interface {
	Field() string
	Reason() string
	Key() bool
	Cause() error
	ErrorName() string
} = DeclineOfferRequestValidationError{}

func (m *DeclineOfferResponse) Validate() error {
	return m.validate(false)
}

func (m *DeclineOfferResponse) ValidateAll() error {
	return m.validate(true)
}

func (m *DeclineOfferResponse) validate(all bool) error {
	if m == nil {
		return nil
	}

	var errors []error

	if len(errors) > 0 {
		return DeclineOfferResponseMultiError(errors)
	}

	return nil
}

type DeclineOfferResponseMultiError []error

func (m DeclineOfferResponseMultiError) Error() string {
	msgs := make([]string, 0, len(m))
	for _, err := range m {
		msgs = append(msgs, err.Error())
	}
	return strings.Join(msgs, "; ")
}

func (m DeclineOfferResponseMultiError) AllErrors() []error { return m }

type DeclineOfferResponseValidationError struct {
	field  string
	reason string
	cause  error
	key    bool
}

func (e DeclineOfferResponseValidationError) Field() string { return e.field }

func (e DeclineOfferResponseValidationError) Reason() string { return e.reason }

func (e DeclineOfferResponseValidationError) Cause() error { return e.cause }

func (e DeclineOfferResponseValidationError) Key() bool { return e.key }

func (e DeclineOfferResponseValidationError) ErrorName() string {
	return "DeclineOfferResponseValidationError"
}

func (e DeclineOfferResponseValidationError) Error() string {
	cause := ""
	if e.cause != nil {
		cause = fmt.Sprintf(" | caused by: %v", e.cause)
	}

	key := ""
	if e.key {
		key = "key for "
	}

	return fmt.Sprintf(
		"invalid %sDeclineOfferResponse.%s: %s%s",
		key,
		e.field,
		e.reason,
		cause)
}

var _ error = DeclineOfferResponseValidationError{}

var _ interface {
	Field() string
	Reason() string
	Key() bool
	Cause() error
	ErrorName() string
} = DeclineOfferResponseValidationError{}

func (m *RevokeOfferRequest) Validate() error {
	return m.validate(false)
}

func (m *RevokeOfferRequest) ValidateAll() error {
	return m.validate(true)
}

func (m *RevokeOfferRequest) validate(all bool) error {
	if m == nil {
		return nil
	}

	var errors []error

	if err := m._validateUuid(m.GetOfferId()); err != nil {
		err = RevokeOfferRequestValidationError{
			field:  "OfferId",
			reason: "value must be a valid UUID",
			cause:  err,
		}
		if !all {
			return err
		}
		errors = append(errors, err)
	}

	if m.GetExpectedVersion() <= 0 {
		err := RevokeOfferRequestValidationError{
			field:  "ExpectedVersion",
			reason: "value must be greater than 0",
		}
		if !all {
			return err
		}
		errors = append(errors, err)
	}

	if m.GetExpectedApplicationVersion() <= 0 {
		err := RevokeOfferRequestValidationError{
			field:  "ExpectedApplicationVersion",
			reason: "value must be greater than 0",
		}
		if !all {
			return err
		}
		errors = append(errors, err)
	}

	if len(errors) > 0 {
		return RevokeOfferRequestMultiError(errors)
	}

	return nil
}

func (m *RevokeOfferRequest) _validateUuid(uuid string) error {
	if matched := _offer_service_uuidPattern.MatchString(uuid); !matched {
		return errors.New("invalid uuid format")
	}

	return nil
}

type RevokeOfferRequestMultiError []error

func (m RevokeOfferRequestMultiError) Error() string {
	msgs := make([]string, 0, len(m))
	for _, err := range m {
		msgs = append(msgs, err.Error())
	}
	return strings.Join(msgs, "; ")
}

func (m RevokeOfferRequestMultiError) AllErrors() []error { return m }

type RevokeOfferRequestValidationError struct {
	field  string
	reason string
	cause  error
	key    bool
}

func (e RevokeOfferRequestValidationError) Field() string { return e.field }

func (e RevokeOfferRequestValidationError) Reason() string { return e.reason }

func (e RevokeOfferRequestValidationError) Cause() error { return e.cause }

func (e RevokeOfferRequestValidationError) Key() bool { return e.key }

func (e RevokeOfferRequestValidationError) ErrorName() string {
	return "RevokeOfferRequestValidationError"
}

func (e RevokeOfferRequestValidationError) Error() string {
	cause := ""
	if e.cause != nil {
		cause = fmt.Sprintf(" | caused by: %v", e.cause)
	}

	key := ""
	if e.key {
		key = "key for "
	}

	return fmt.Sprintf(
		"invalid %sRevokeOfferRequest.%s: %s%s",
		key,
		e.field,
		e.reason,
		cause)
}

var _ error = RevokeOfferRequestValidationError{}

var _ interface {
	Field() string
	Reason() string
	Key() bool
	Cause() error
	ErrorName() string
} = RevokeOfferRequestValidationError{}

func (m *RevokeOfferResponse) Validate() error {
	return m.validate(false)
}

func (m *RevokeOfferResponse) ValidateAll() error {
	return m.validate(true)
}

func (m *RevokeOfferResponse) validate(all bool) error {
	if m == nil {
		return nil
	}

	var errors []error

	if len(errors) > 0 {
		return RevokeOfferResponseMultiError(errors)
	}

	return nil
}

type RevokeOfferResponseMultiError []error

func (m RevokeOfferResponseMultiError) Error() string {
	msgs := make([]string, 0, len(m))
	for _, err := range m {
		msgs = append(msgs, err.Error())
	}
	return strings.Join(msgs, "; ")
}

func (m RevokeOfferResponseMultiError) AllErrors() []error { return m }

type RevokeOfferResponseValidationError struct {
	field  string
	reason string
	cause  error
	key    bool
}

func (e RevokeOfferResponseValidationError) Field() string { return e.field }

func (e RevokeOfferResponseValidationError) Reason() string { return e.reason }

func (e RevokeOfferResponseValidationError) Cause() error { return e.cause }

func (e RevokeOfferResponseValidationError) Key() bool { return e.key }

func (e RevokeOfferResponseValidationError) ErrorName() string {
	return "RevokeOfferResponseValidationError"
}

func (e RevokeOfferResponseValidationError) Error() string {
	cause := ""
	if e.cause != nil {
		cause = fmt.Sprintf(" | caused by: %v", e.cause)
	}

	key := ""
	if e.key {
		key = "key for "
	}

	return fmt.Sprintf(
		"invalid %sRevokeOfferResponse.%s: %s%s",
		key,
		e.field,
		e.reason,
		cause)
}

var _ error = RevokeOfferResponseValidationError{}

var _ interface {
	Field() string
	Reason() string
	Key() bool
	Cause() error
	ErrorName() string
} = RevokeOfferResponseValidationError{}

func (m *GetOfferRequest) Validate() error {
	return m.validate(false)
}

func (m *GetOfferRequest) ValidateAll() error {
	return m.validate(true)
}

func (m *GetOfferRequest) validate(all bool) error {
	if m == nil {
		return nil
	}

	var errors []error

	if err := m._validateUuid(m.GetOfferId()); err != nil {
		err = GetOfferRequestValidationError{
			field:  "OfferId",
			reason: "value must be a valid UUID",
			cause:  err,
		}
		if !all {
			return err
		}
		errors = append(errors, err)
	}

	if len(errors) > 0 {
		return GetOfferRequestMultiError(errors)
	}

	return nil
}

func (m *GetOfferRequest) _validateUuid(uuid string) error {
	if matched := _offer_service_uuidPattern.MatchString(uuid); !matched {
		return errors.New("invalid uuid format")
	}

	return nil
}

type GetOfferRequestMultiError []error

func (m GetOfferRequestMultiError) Error() string {
	msgs := make([]string, 0, len(m))
	for _, err := range m {
		msgs = append(msgs, err.Error())
	}
	return strings.Join(msgs, "; ")
}

func (m GetOfferRequestMultiError) AllErrors() []error { return m }

type GetOfferRequestValidationError struct {
	field  string
	reason string
	cause  error
	key    bool
}

func (e GetOfferRequestValidationError) Field() string { return e.field }

func (e GetOfferRequestValidationError) Reason() string { return e.reason }

func (e GetOfferRequestValidationError) Cause() error { return e.cause }

func (e GetOfferRequestValidationError) Key() bool { return e.key }

func (e GetOfferRequestValidationError) ErrorName() string { return "GetOfferRequestValidationError" }

func (e GetOfferRequestValidationError) Error() string {
	cause := ""
	if e.cause != nil {
		cause = fmt.Sprintf(" | caused by: %v", e.cause)
	}

	key := ""
	if e.key {
		key = "key for "
	}

	return fmt.Sprintf(
		"invalid %sGetOfferRequest.%s: %s%s",
		key,
		e.field,
		e.reason,
		cause)
}

var _ error = GetOfferRequestValidationError{}

var _ interface {
	Field() string
	Reason() string
	Key() bool
	Cause() error
	ErrorName() string
} = GetOfferRequestValidationError{}

func (m *GetOfferResponse) Validate() error {
	return m.validate(false)
}

func (m *GetOfferResponse) ValidateAll() error {
	return m.validate(true)
}

func (m *GetOfferResponse) validate(all bool) error {
	if m == nil {
		return nil
	}

	var errors []error

	if all {
		switch v := interface{}(m.GetOffer()).(type) {
		case interface{ ValidateAll() error }:
			if err := v.ValidateAll(); err != nil {
				errors = append(errors, GetOfferResponseValidationError{
					field:  "Offer",
					reason: "embedded message failed validation",
					cause:  err,
				})
			}
		case interface{ Validate() error }:
			if err := v.Validate(); err != nil {
				errors = append(errors, GetOfferResponseValidationError{
					field:  "Offer",
					reason: "embedded message failed validation",
					cause:  err,
				})
			}
		}
	} else if v, ok := interface{}(m.GetOffer()).(interface{ Validate() error }); ok {
		if err := v.Validate(); err != nil {
			return GetOfferResponseValidationError{
				field:  "Offer",
				reason: "embedded message failed validation",
				cause:  err,
			}
		}
	}

	if len(errors) > 0 {
		return GetOfferResponseMultiError(errors)
	}

	return nil
}

type GetOfferResponseMultiError []error

func (m GetOfferResponseMultiError) Error() string {
	msgs := make([]string, 0, len(m))
	for _, err := range m {
		msgs = append(msgs, err.Error())
	}
	return strings.Join(msgs, "; ")
}

func (m GetOfferResponseMultiError) AllErrors() []error { return m }

type GetOfferResponseValidationError struct {
	field  string
	reason string
	cause  error
	key    bool
}

func (e GetOfferResponseValidationError) Field() string { return e.field }

func (e GetOfferResponseValidationError) Reason() string { return e.reason }

func (e GetOfferResponseValidationError) Cause() error { return e.cause }

func (e GetOfferResponseValidationError) Key() bool { return e.key }

func (e GetOfferResponseValidationError) ErrorName() string { return "GetOfferResponseValidationError" }

func (e GetOfferResponseValidationError) Error() string {
	cause := ""
	if e.cause != nil {
		cause = fmt.Sprintf(" | caused by: %v", e.cause)
	}

	key := ""
	if e.key {
		key = "key for "
	}

	return fmt.Sprintf(
		"invalid %sGetOfferResponse.%s: %s%s",
		key,
		e.field,
		e.reason,
		cause)
}

var _ error = GetOfferResponseValidationError{}

var _ interface {
	Field() string
	Reason() string
	Key() bool
	Cause() error
	ErrorName() string
} = GetOfferResponseValidationError{}

func (m *GetOfferByApplicationRequest) Validate() error {
	return m.validate(false)
}

func (m *GetOfferByApplicationRequest) ValidateAll() error {
	return m.validate(true)
}

func (m *GetOfferByApplicationRequest) validate(all bool) error {
	if m == nil {
		return nil
	}

	var errors []error

	if err := m._validateUuid(m.GetApplicationId()); err != nil {
		err = GetOfferByApplicationRequestValidationError{
			field:  "ApplicationId",
			reason: "value must be a valid UUID",
			cause:  err,
		}
		if !all {
			return err
		}
		errors = append(errors, err)
	}

	if len(errors) > 0 {
		return GetOfferByApplicationRequestMultiError(errors)
	}

	return nil
}

func (m *GetOfferByApplicationRequest) _validateUuid(uuid string) error {
	if matched := _offer_service_uuidPattern.MatchString(uuid); !matched {
		return errors.New("invalid uuid format")
	}

	return nil
}

type GetOfferByApplicationRequestMultiError []error

func (m GetOfferByApplicationRequestMultiError) Error() string {
	msgs := make([]string, 0, len(m))
	for _, err := range m {
		msgs = append(msgs, err.Error())
	}
	return strings.Join(msgs, "; ")
}

func (m GetOfferByApplicationRequestMultiError) AllErrors() []error { return m }

type GetOfferByApplicationRequestValidationError struct {
	field  string
	reason string
	cause  error
	key    bool
}

func (e GetOfferByApplicationRequestValidationError) Field() string { return e.field }

func (e GetOfferByApplicationRequestValidationError) Reason() string { return e.reason }

func (e GetOfferByApplicationRequestValidationError) Cause() error { return e.cause }

func (e GetOfferByApplicationRequestValidationError) Key() bool { return e.key }

func (e GetOfferByApplicationRequestValidationError) ErrorName() string {
	return "GetOfferByApplicationRequestValidationError"
}

func (e GetOfferByApplicationRequestValidationError) Error() string {
	cause := ""
	if e.cause != nil {
		cause = fmt.Sprintf(" | caused by: %v", e.cause)
	}

	key := ""
	if e.key {
		key = "key for "
	}

	return fmt.Sprintf(
		"invalid %sGetOfferByApplicationRequest.%s: %s%s",
		key,
		e.field,
		e.reason,
		cause)
}

var _ error = GetOfferByApplicationRequestValidationError{}

var _ interface {
	Field() string
	Reason() string
	Key() bool
	Cause() error
	ErrorName() string
} = GetOfferByApplicationRequestValidationError{}

func (m *GetOfferByApplicationResponse) Validate() error {
	return m.validate(false)
}

func (m *GetOfferByApplicationResponse) ValidateAll() error {
	return m.validate(true)
}

func (m *GetOfferByApplicationResponse) validate(all bool) error {
	if m == nil {
		return nil
	}

	var errors []error

	if all {
		switch v := interface{}(m.GetOffer()).(type) {
		case interface{ ValidateAll() error }:
			if err := v.ValidateAll(); err != nil {
				errors = append(errors, GetOfferByApplicationResponseValidationError{
					field:  "Offer",
					reason: "embedded message failed validation",
					cause:  err,
				})
			}
		case interface{ Validate() error }:
			if err := v.Validate(); err != nil {
				errors = append(errors, GetOfferByApplicationResponseValidationError{
					field:  "Offer",
					reason: "embedded message failed validation",
					cause:  err,
				})
			}
		}
	} else if v, ok := interface{}(m.GetOffer()).(interface{ Validate() error }); ok {
		if err := v.Validate(); err != nil {
			return GetOfferByApplicationResponseValidationError{
				field:  "Offer",
				reason: "embedded message failed validation",
				cause:  err,
			}
		}
	}

	if len(errors) > 0 {
		return GetOfferByApplicationResponseMultiError(errors)
	}

	return nil
}

type GetOfferByApplicationResponseMultiError []error

func (m GetOfferByApplicationResponseMultiError) Error() string {
	msgs := make([]string, 0, len(m))
	for _, err := range m {
		msgs = append(msgs, err.Error())
	}
	return strings.Join(msgs, "; ")
}

func (m GetOfferByApplicationResponseMultiError) AllErrors() []error { return m }

type GetOfferByApplicationResponseValidationError struct {
	field  string
	reason string
	cause  error
	key    bool
}

func (e GetOfferByApplicationResponseValidationError) Field() string { return e.field }

func (e GetOfferByApplicationResponseValidationError) Reason() string { return e.reason }

func (e GetOfferByApplicationResponseValidationError) Cause() error { return e.cause }

func (e GetOfferByApplicationResponseValidationError) Key() bool { return e.key }

func (e GetOfferByApplicationResponseValidationError) ErrorName() string {
	return "GetOfferByApplicationResponseValidationError"
}

func (e GetOfferByApplicationResponseValidationError) Error() string {
	cause := ""
	if e.cause != nil {
		cause = fmt.Sprintf(" | caused by: %v", e.cause)
	}

	key := ""
	if e.key {
		key = "key for "
	}

	return fmt.Sprintf(
		"invalid %sGetOfferByApplicationResponse.%s: %s%s",
		key,
		e.field,
		e.reason,
		cause)
}

var _ error = GetOfferByApplicationResponseValidationError{}

var _ interface {
	Field() string
	Reason() string
	Key() bool
	Cause() error
	ErrorName() string
} = GetOfferByApplicationResponseValidationError{}
