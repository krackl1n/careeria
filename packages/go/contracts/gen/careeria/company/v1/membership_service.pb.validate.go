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

var _membership_service_uuidPattern = regexp.MustCompile("^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$")

func (m *InviteMemberRequest) Validate() error {
	return m.validate(false)
}

func (m *InviteMemberRequest) ValidateAll() error {
	return m.validate(true)
}

func (m *InviteMemberRequest) validate(all bool) error {
	if m == nil {
		return nil
	}

	var errors []error

	if err := m._validateUuid(m.GetCompanyId()); err != nil {
		err = InviteMemberRequestValidationError{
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
		err := InviteMemberRequestValidationError{
			field:  "ExpectedCompanyVersion",
			reason: "value must be greater than 0",
		}
		if !all {
			return err
		}
		errors = append(errors, err)
	}

	if err := m._validateUuid(m.GetCreateRequestId()); err != nil {
		err = InviteMemberRequestValidationError{
			field:  "CreateRequestId",
			reason: "value must be a valid UUID",
			cause:  err,
		}
		if !all {
			return err
		}
		errors = append(errors, err)
	}

	if err := m._validateUuid(m.GetInviteeIdentityId()); err != nil {
		err = InviteMemberRequestValidationError{
			field:  "InviteeIdentityId",
			reason: "value must be a valid UUID",
			cause:  err,
		}
		if !all {
			return err
		}
		errors = append(errors, err)
	}

	if _, ok := _InviteMemberRequest_ProposedRole_NotInLookup[m.GetProposedRole()]; ok {
		err := InviteMemberRequestValidationError{
			field:  "ProposedRole",
			reason: "value must not be in list [MEMBER_ROLE_UNSPECIFIED MEMBER_ROLE_OWNER]",
		}
		if !all {
			return err
		}
		errors = append(errors, err)
	}

	if _, ok := MemberRole_name[int32(m.GetProposedRole())]; !ok {
		err := InviteMemberRequestValidationError{
			field:  "ProposedRole",
			reason: "value must be one of the defined enum values",
		}
		if !all {
			return err
		}
		errors = append(errors, err)
	}

	if m.GetExpiresAt() == nil {
		err := InviteMemberRequestValidationError{
			field:  "ExpiresAt",
			reason: "value is required",
		}
		if !all {
			return err
		}
		errors = append(errors, err)
	}

	if len(errors) > 0 {
		return InviteMemberRequestMultiError(errors)
	}

	return nil
}

func (m *InviteMemberRequest) _validateUuid(uuid string) error {
	if matched := _membership_service_uuidPattern.MatchString(uuid); !matched {
		return errors.New("invalid uuid format")
	}

	return nil
}

type InviteMemberRequestMultiError []error

func (m InviteMemberRequestMultiError) Error() string {
	msgs := make([]string, 0, len(m))
	for _, err := range m {
		msgs = append(msgs, err.Error())
	}
	return strings.Join(msgs, "; ")
}

func (m InviteMemberRequestMultiError) AllErrors() []error { return m }

type InviteMemberRequestValidationError struct {
	field  string
	reason string
	cause  error
	key    bool
}

func (e InviteMemberRequestValidationError) Field() string { return e.field }

func (e InviteMemberRequestValidationError) Reason() string { return e.reason }

func (e InviteMemberRequestValidationError) Cause() error { return e.cause }

func (e InviteMemberRequestValidationError) Key() bool { return e.key }

func (e InviteMemberRequestValidationError) ErrorName() string {
	return "InviteMemberRequestValidationError"
}

func (e InviteMemberRequestValidationError) Error() string {
	cause := ""
	if e.cause != nil {
		cause = fmt.Sprintf(" | caused by: %v", e.cause)
	}

	key := ""
	if e.key {
		key = "key for "
	}

	return fmt.Sprintf(
		"invalid %sInviteMemberRequest.%s: %s%s",
		key,
		e.field,
		e.reason,
		cause)
}

var _ error = InviteMemberRequestValidationError{}

var _ interface {
	Field() string
	Reason() string
	Key() bool
	Cause() error
	ErrorName() string
} = InviteMemberRequestValidationError{}

var _InviteMemberRequest_ProposedRole_NotInLookup = map[MemberRole]struct{}{
	0: {},
	1: {},
}

func (m *InviteMemberResponse) Validate() error {
	return m.validate(false)
}

func (m *InviteMemberResponse) ValidateAll() error {
	return m.validate(true)
}

func (m *InviteMemberResponse) validate(all bool) error {
	if m == nil {
		return nil
	}

	var errors []error

	if all {
		switch v := interface{}(m.GetInvitation()).(type) {
		case interface{ ValidateAll() error }:
			if err := v.ValidateAll(); err != nil {
				errors = append(errors, InviteMemberResponseValidationError{
					field:  "Invitation",
					reason: "embedded message failed validation",
					cause:  err,
				})
			}
		case interface{ Validate() error }:
			if err := v.Validate(); err != nil {
				errors = append(errors, InviteMemberResponseValidationError{
					field:  "Invitation",
					reason: "embedded message failed validation",
					cause:  err,
				})
			}
		}
	} else if v, ok := interface{}(m.GetInvitation()).(interface{ Validate() error }); ok {
		if err := v.Validate(); err != nil {
			return InviteMemberResponseValidationError{
				field:  "Invitation",
				reason: "embedded message failed validation",
				cause:  err,
			}
		}
	}

	if len(errors) > 0 {
		return InviteMemberResponseMultiError(errors)
	}

	return nil
}

type InviteMemberResponseMultiError []error

func (m InviteMemberResponseMultiError) Error() string {
	msgs := make([]string, 0, len(m))
	for _, err := range m {
		msgs = append(msgs, err.Error())
	}
	return strings.Join(msgs, "; ")
}

func (m InviteMemberResponseMultiError) AllErrors() []error { return m }

type InviteMemberResponseValidationError struct {
	field  string
	reason string
	cause  error
	key    bool
}

func (e InviteMemberResponseValidationError) Field() string { return e.field }

func (e InviteMemberResponseValidationError) Reason() string { return e.reason }

func (e InviteMemberResponseValidationError) Cause() error { return e.cause }

func (e InviteMemberResponseValidationError) Key() bool { return e.key }

func (e InviteMemberResponseValidationError) ErrorName() string {
	return "InviteMemberResponseValidationError"
}

func (e InviteMemberResponseValidationError) Error() string {
	cause := ""
	if e.cause != nil {
		cause = fmt.Sprintf(" | caused by: %v", e.cause)
	}

	key := ""
	if e.key {
		key = "key for "
	}

	return fmt.Sprintf(
		"invalid %sInviteMemberResponse.%s: %s%s",
		key,
		e.field,
		e.reason,
		cause)
}

var _ error = InviteMemberResponseValidationError{}

var _ interface {
	Field() string
	Reason() string
	Key() bool
	Cause() error
	ErrorName() string
} = InviteMemberResponseValidationError{}

func (m *GetInvitationRequest) Validate() error {
	return m.validate(false)
}

func (m *GetInvitationRequest) ValidateAll() error {
	return m.validate(true)
}

func (m *GetInvitationRequest) validate(all bool) error {
	if m == nil {
		return nil
	}

	var errors []error

	if err := m._validateUuid(m.GetCompanyId()); err != nil {
		err = GetInvitationRequestValidationError{
			field:  "CompanyId",
			reason: "value must be a valid UUID",
			cause:  err,
		}
		if !all {
			return err
		}
		errors = append(errors, err)
	}

	if err := m._validateUuid(m.GetInvitationId()); err != nil {
		err = GetInvitationRequestValidationError{
			field:  "InvitationId",
			reason: "value must be a valid UUID",
			cause:  err,
		}
		if !all {
			return err
		}
		errors = append(errors, err)
	}

	if len(errors) > 0 {
		return GetInvitationRequestMultiError(errors)
	}

	return nil
}

func (m *GetInvitationRequest) _validateUuid(uuid string) error {
	if matched := _membership_service_uuidPattern.MatchString(uuid); !matched {
		return errors.New("invalid uuid format")
	}

	return nil
}

type GetInvitationRequestMultiError []error

func (m GetInvitationRequestMultiError) Error() string {
	msgs := make([]string, 0, len(m))
	for _, err := range m {
		msgs = append(msgs, err.Error())
	}
	return strings.Join(msgs, "; ")
}

func (m GetInvitationRequestMultiError) AllErrors() []error { return m }

type GetInvitationRequestValidationError struct {
	field  string
	reason string
	cause  error
	key    bool
}

func (e GetInvitationRequestValidationError) Field() string { return e.field }

func (e GetInvitationRequestValidationError) Reason() string { return e.reason }

func (e GetInvitationRequestValidationError) Cause() error { return e.cause }

func (e GetInvitationRequestValidationError) Key() bool { return e.key }

func (e GetInvitationRequestValidationError) ErrorName() string {
	return "GetInvitationRequestValidationError"
}

func (e GetInvitationRequestValidationError) Error() string {
	cause := ""
	if e.cause != nil {
		cause = fmt.Sprintf(" | caused by: %v", e.cause)
	}

	key := ""
	if e.key {
		key = "key for "
	}

	return fmt.Sprintf(
		"invalid %sGetInvitationRequest.%s: %s%s",
		key,
		e.field,
		e.reason,
		cause)
}

var _ error = GetInvitationRequestValidationError{}

var _ interface {
	Field() string
	Reason() string
	Key() bool
	Cause() error
	ErrorName() string
} = GetInvitationRequestValidationError{}

func (m *GetInvitationResponse) Validate() error {
	return m.validate(false)
}

func (m *GetInvitationResponse) ValidateAll() error {
	return m.validate(true)
}

func (m *GetInvitationResponse) validate(all bool) error {
	if m == nil {
		return nil
	}

	var errors []error

	if all {
		switch v := interface{}(m.GetInvitation()).(type) {
		case interface{ ValidateAll() error }:
			if err := v.ValidateAll(); err != nil {
				errors = append(errors, GetInvitationResponseValidationError{
					field:  "Invitation",
					reason: "embedded message failed validation",
					cause:  err,
				})
			}
		case interface{ Validate() error }:
			if err := v.Validate(); err != nil {
				errors = append(errors, GetInvitationResponseValidationError{
					field:  "Invitation",
					reason: "embedded message failed validation",
					cause:  err,
				})
			}
		}
	} else if v, ok := interface{}(m.GetInvitation()).(interface{ Validate() error }); ok {
		if err := v.Validate(); err != nil {
			return GetInvitationResponseValidationError{
				field:  "Invitation",
				reason: "embedded message failed validation",
				cause:  err,
			}
		}
	}

	if len(errors) > 0 {
		return GetInvitationResponseMultiError(errors)
	}

	return nil
}

type GetInvitationResponseMultiError []error

func (m GetInvitationResponseMultiError) Error() string {
	msgs := make([]string, 0, len(m))
	for _, err := range m {
		msgs = append(msgs, err.Error())
	}
	return strings.Join(msgs, "; ")
}

func (m GetInvitationResponseMultiError) AllErrors() []error { return m }

type GetInvitationResponseValidationError struct {
	field  string
	reason string
	cause  error
	key    bool
}

func (e GetInvitationResponseValidationError) Field() string { return e.field }

func (e GetInvitationResponseValidationError) Reason() string { return e.reason }

func (e GetInvitationResponseValidationError) Cause() error { return e.cause }

func (e GetInvitationResponseValidationError) Key() bool { return e.key }

func (e GetInvitationResponseValidationError) ErrorName() string {
	return "GetInvitationResponseValidationError"
}

func (e GetInvitationResponseValidationError) Error() string {
	cause := ""
	if e.cause != nil {
		cause = fmt.Sprintf(" | caused by: %v", e.cause)
	}

	key := ""
	if e.key {
		key = "key for "
	}

	return fmt.Sprintf(
		"invalid %sGetInvitationResponse.%s: %s%s",
		key,
		e.field,
		e.reason,
		cause)
}

var _ error = GetInvitationResponseValidationError{}

var _ interface {
	Field() string
	Reason() string
	Key() bool
	Cause() error
	ErrorName() string
} = GetInvitationResponseValidationError{}

func (m *RevokeInvitationRequest) Validate() error {
	return m.validate(false)
}

func (m *RevokeInvitationRequest) ValidateAll() error {
	return m.validate(true)
}

func (m *RevokeInvitationRequest) validate(all bool) error {
	if m == nil {
		return nil
	}

	var errors []error

	if err := m._validateUuid(m.GetCompanyId()); err != nil {
		err = RevokeInvitationRequestValidationError{
			field:  "CompanyId",
			reason: "value must be a valid UUID",
			cause:  err,
		}
		if !all {
			return err
		}
		errors = append(errors, err)
	}

	if err := m._validateUuid(m.GetInvitationId()); err != nil {
		err = RevokeInvitationRequestValidationError{
			field:  "InvitationId",
			reason: "value must be a valid UUID",
			cause:  err,
		}
		if !all {
			return err
		}
		errors = append(errors, err)
	}

	if m.GetExpectedCompanyVersion() <= 0 {
		err := RevokeInvitationRequestValidationError{
			field:  "ExpectedCompanyVersion",
			reason: "value must be greater than 0",
		}
		if !all {
			return err
		}
		errors = append(errors, err)
	}

	if m.GetExpectedVersion() <= 0 {
		err := RevokeInvitationRequestValidationError{
			field:  "ExpectedVersion",
			reason: "value must be greater than 0",
		}
		if !all {
			return err
		}
		errors = append(errors, err)
	}

	if len(errors) > 0 {
		return RevokeInvitationRequestMultiError(errors)
	}

	return nil
}

func (m *RevokeInvitationRequest) _validateUuid(uuid string) error {
	if matched := _membership_service_uuidPattern.MatchString(uuid); !matched {
		return errors.New("invalid uuid format")
	}

	return nil
}

type RevokeInvitationRequestMultiError []error

func (m RevokeInvitationRequestMultiError) Error() string {
	msgs := make([]string, 0, len(m))
	for _, err := range m {
		msgs = append(msgs, err.Error())
	}
	return strings.Join(msgs, "; ")
}

func (m RevokeInvitationRequestMultiError) AllErrors() []error { return m }

type RevokeInvitationRequestValidationError struct {
	field  string
	reason string
	cause  error
	key    bool
}

func (e RevokeInvitationRequestValidationError) Field() string { return e.field }

func (e RevokeInvitationRequestValidationError) Reason() string { return e.reason }

func (e RevokeInvitationRequestValidationError) Cause() error { return e.cause }

func (e RevokeInvitationRequestValidationError) Key() bool { return e.key }

func (e RevokeInvitationRequestValidationError) ErrorName() string {
	return "RevokeInvitationRequestValidationError"
}

func (e RevokeInvitationRequestValidationError) Error() string {
	cause := ""
	if e.cause != nil {
		cause = fmt.Sprintf(" | caused by: %v", e.cause)
	}

	key := ""
	if e.key {
		key = "key for "
	}

	return fmt.Sprintf(
		"invalid %sRevokeInvitationRequest.%s: %s%s",
		key,
		e.field,
		e.reason,
		cause)
}

var _ error = RevokeInvitationRequestValidationError{}

var _ interface {
	Field() string
	Reason() string
	Key() bool
	Cause() error
	ErrorName() string
} = RevokeInvitationRequestValidationError{}

func (m *RevokeInvitationResponse) Validate() error {
	return m.validate(false)
}

func (m *RevokeInvitationResponse) ValidateAll() error {
	return m.validate(true)
}

func (m *RevokeInvitationResponse) validate(all bool) error {
	if m == nil {
		return nil
	}

	var errors []error

	if all {
		switch v := interface{}(m.GetInvitation()).(type) {
		case interface{ ValidateAll() error }:
			if err := v.ValidateAll(); err != nil {
				errors = append(errors, RevokeInvitationResponseValidationError{
					field:  "Invitation",
					reason: "embedded message failed validation",
					cause:  err,
				})
			}
		case interface{ Validate() error }:
			if err := v.Validate(); err != nil {
				errors = append(errors, RevokeInvitationResponseValidationError{
					field:  "Invitation",
					reason: "embedded message failed validation",
					cause:  err,
				})
			}
		}
	} else if v, ok := interface{}(m.GetInvitation()).(interface{ Validate() error }); ok {
		if err := v.Validate(); err != nil {
			return RevokeInvitationResponseValidationError{
				field:  "Invitation",
				reason: "embedded message failed validation",
				cause:  err,
			}
		}
	}

	if len(errors) > 0 {
		return RevokeInvitationResponseMultiError(errors)
	}

	return nil
}

type RevokeInvitationResponseMultiError []error

func (m RevokeInvitationResponseMultiError) Error() string {
	msgs := make([]string, 0, len(m))
	for _, err := range m {
		msgs = append(msgs, err.Error())
	}
	return strings.Join(msgs, "; ")
}

func (m RevokeInvitationResponseMultiError) AllErrors() []error { return m }

type RevokeInvitationResponseValidationError struct {
	field  string
	reason string
	cause  error
	key    bool
}

func (e RevokeInvitationResponseValidationError) Field() string { return e.field }

func (e RevokeInvitationResponseValidationError) Reason() string { return e.reason }

func (e RevokeInvitationResponseValidationError) Cause() error { return e.cause }

func (e RevokeInvitationResponseValidationError) Key() bool { return e.key }

func (e RevokeInvitationResponseValidationError) ErrorName() string {
	return "RevokeInvitationResponseValidationError"
}

func (e RevokeInvitationResponseValidationError) Error() string {
	cause := ""
	if e.cause != nil {
		cause = fmt.Sprintf(" | caused by: %v", e.cause)
	}

	key := ""
	if e.key {
		key = "key for "
	}

	return fmt.Sprintf(
		"invalid %sRevokeInvitationResponse.%s: %s%s",
		key,
		e.field,
		e.reason,
		cause)
}

var _ error = RevokeInvitationResponseValidationError{}

var _ interface {
	Field() string
	Reason() string
	Key() bool
	Cause() error
	ErrorName() string
} = RevokeInvitationResponseValidationError{}

func (m *AcceptInvitationRequest) Validate() error {
	return m.validate(false)
}

func (m *AcceptInvitationRequest) ValidateAll() error {
	return m.validate(true)
}

func (m *AcceptInvitationRequest) validate(all bool) error {
	if m == nil {
		return nil
	}

	var errors []error

	if err := m._validateUuid(m.GetCompanyId()); err != nil {
		err = AcceptInvitationRequestValidationError{
			field:  "CompanyId",
			reason: "value must be a valid UUID",
			cause:  err,
		}
		if !all {
			return err
		}
		errors = append(errors, err)
	}

	if err := m._validateUuid(m.GetInvitationId()); err != nil {
		err = AcceptInvitationRequestValidationError{
			field:  "InvitationId",
			reason: "value must be a valid UUID",
			cause:  err,
		}
		if !all {
			return err
		}
		errors = append(errors, err)
	}

	if m.GetExpectedCompanyVersion() <= 0 {
		err := AcceptInvitationRequestValidationError{
			field:  "ExpectedCompanyVersion",
			reason: "value must be greater than 0",
		}
		if !all {
			return err
		}
		errors = append(errors, err)
	}

	if m.GetExpectedVersion() <= 0 {
		err := AcceptInvitationRequestValidationError{
			field:  "ExpectedVersion",
			reason: "value must be greater than 0",
		}
		if !all {
			return err
		}
		errors = append(errors, err)
	}

	if len(errors) > 0 {
		return AcceptInvitationRequestMultiError(errors)
	}

	return nil
}

func (m *AcceptInvitationRequest) _validateUuid(uuid string) error {
	if matched := _membership_service_uuidPattern.MatchString(uuid); !matched {
		return errors.New("invalid uuid format")
	}

	return nil
}

type AcceptInvitationRequestMultiError []error

func (m AcceptInvitationRequestMultiError) Error() string {
	msgs := make([]string, 0, len(m))
	for _, err := range m {
		msgs = append(msgs, err.Error())
	}
	return strings.Join(msgs, "; ")
}

func (m AcceptInvitationRequestMultiError) AllErrors() []error { return m }

type AcceptInvitationRequestValidationError struct {
	field  string
	reason string
	cause  error
	key    bool
}

func (e AcceptInvitationRequestValidationError) Field() string { return e.field }

func (e AcceptInvitationRequestValidationError) Reason() string { return e.reason }

func (e AcceptInvitationRequestValidationError) Cause() error { return e.cause }

func (e AcceptInvitationRequestValidationError) Key() bool { return e.key }

func (e AcceptInvitationRequestValidationError) ErrorName() string {
	return "AcceptInvitationRequestValidationError"
}

func (e AcceptInvitationRequestValidationError) Error() string {
	cause := ""
	if e.cause != nil {
		cause = fmt.Sprintf(" | caused by: %v", e.cause)
	}

	key := ""
	if e.key {
		key = "key for "
	}

	return fmt.Sprintf(
		"invalid %sAcceptInvitationRequest.%s: %s%s",
		key,
		e.field,
		e.reason,
		cause)
}

var _ error = AcceptInvitationRequestValidationError{}

var _ interface {
	Field() string
	Reason() string
	Key() bool
	Cause() error
	ErrorName() string
} = AcceptInvitationRequestValidationError{}

func (m *AcceptInvitationResponse) Validate() error {
	return m.validate(false)
}

func (m *AcceptInvitationResponse) ValidateAll() error {
	return m.validate(true)
}

func (m *AcceptInvitationResponse) validate(all bool) error {
	if m == nil {
		return nil
	}

	var errors []error

	if all {
		switch v := interface{}(m.GetInvitation()).(type) {
		case interface{ ValidateAll() error }:
			if err := v.ValidateAll(); err != nil {
				errors = append(errors, AcceptInvitationResponseValidationError{
					field:  "Invitation",
					reason: "embedded message failed validation",
					cause:  err,
				})
			}
		case interface{ Validate() error }:
			if err := v.Validate(); err != nil {
				errors = append(errors, AcceptInvitationResponseValidationError{
					field:  "Invitation",
					reason: "embedded message failed validation",
					cause:  err,
				})
			}
		}
	} else if v, ok := interface{}(m.GetInvitation()).(interface{ Validate() error }); ok {
		if err := v.Validate(); err != nil {
			return AcceptInvitationResponseValidationError{
				field:  "Invitation",
				reason: "embedded message failed validation",
				cause:  err,
			}
		}
	}

	if all {
		switch v := interface{}(m.GetMember()).(type) {
		case interface{ ValidateAll() error }:
			if err := v.ValidateAll(); err != nil {
				errors = append(errors, AcceptInvitationResponseValidationError{
					field:  "Member",
					reason: "embedded message failed validation",
					cause:  err,
				})
			}
		case interface{ Validate() error }:
			if err := v.Validate(); err != nil {
				errors = append(errors, AcceptInvitationResponseValidationError{
					field:  "Member",
					reason: "embedded message failed validation",
					cause:  err,
				})
			}
		}
	} else if v, ok := interface{}(m.GetMember()).(interface{ Validate() error }); ok {
		if err := v.Validate(); err != nil {
			return AcceptInvitationResponseValidationError{
				field:  "Member",
				reason: "embedded message failed validation",
				cause:  err,
			}
		}
	}

	if len(errors) > 0 {
		return AcceptInvitationResponseMultiError(errors)
	}

	return nil
}

type AcceptInvitationResponseMultiError []error

func (m AcceptInvitationResponseMultiError) Error() string {
	msgs := make([]string, 0, len(m))
	for _, err := range m {
		msgs = append(msgs, err.Error())
	}
	return strings.Join(msgs, "; ")
}

func (m AcceptInvitationResponseMultiError) AllErrors() []error { return m }

type AcceptInvitationResponseValidationError struct {
	field  string
	reason string
	cause  error
	key    bool
}

func (e AcceptInvitationResponseValidationError) Field() string { return e.field }

func (e AcceptInvitationResponseValidationError) Reason() string { return e.reason }

func (e AcceptInvitationResponseValidationError) Cause() error { return e.cause }

func (e AcceptInvitationResponseValidationError) Key() bool { return e.key }

func (e AcceptInvitationResponseValidationError) ErrorName() string {
	return "AcceptInvitationResponseValidationError"
}

func (e AcceptInvitationResponseValidationError) Error() string {
	cause := ""
	if e.cause != nil {
		cause = fmt.Sprintf(" | caused by: %v", e.cause)
	}

	key := ""
	if e.key {
		key = "key for "
	}

	return fmt.Sprintf(
		"invalid %sAcceptInvitationResponse.%s: %s%s",
		key,
		e.field,
		e.reason,
		cause)
}

var _ error = AcceptInvitationResponseValidationError{}

var _ interface {
	Field() string
	Reason() string
	Key() bool
	Cause() error
	ErrorName() string
} = AcceptInvitationResponseValidationError{}

func (m *ChangeRoleRequest) Validate() error {
	return m.validate(false)
}

func (m *ChangeRoleRequest) ValidateAll() error {
	return m.validate(true)
}

func (m *ChangeRoleRequest) validate(all bool) error {
	if m == nil {
		return nil
	}

	var errors []error

	if err := m._validateUuid(m.GetCompanyId()); err != nil {
		err = ChangeRoleRequestValidationError{
			field:  "CompanyId",
			reason: "value must be a valid UUID",
			cause:  err,
		}
		if !all {
			return err
		}
		errors = append(errors, err)
	}

	if err := m._validateUuid(m.GetMemberId()); err != nil {
		err = ChangeRoleRequestValidationError{
			field:  "MemberId",
			reason: "value must be a valid UUID",
			cause:  err,
		}
		if !all {
			return err
		}
		errors = append(errors, err)
	}

	if m.GetExpectedCompanyVersion() <= 0 {
		err := ChangeRoleRequestValidationError{
			field:  "ExpectedCompanyVersion",
			reason: "value must be greater than 0",
		}
		if !all {
			return err
		}
		errors = append(errors, err)
	}

	if m.GetExpectedVersion() <= 0 {
		err := ChangeRoleRequestValidationError{
			field:  "ExpectedVersion",
			reason: "value must be greater than 0",
		}
		if !all {
			return err
		}
		errors = append(errors, err)
	}

	if _, ok := _ChangeRoleRequest_Role_NotInLookup[m.GetRole()]; ok {
		err := ChangeRoleRequestValidationError{
			field:  "Role",
			reason: "value must not be in list [MEMBER_ROLE_UNSPECIFIED MEMBER_ROLE_OWNER]",
		}
		if !all {
			return err
		}
		errors = append(errors, err)
	}

	if _, ok := MemberRole_name[int32(m.GetRole())]; !ok {
		err := ChangeRoleRequestValidationError{
			field:  "Role",
			reason: "value must be one of the defined enum values",
		}
		if !all {
			return err
		}
		errors = append(errors, err)
	}

	if len(errors) > 0 {
		return ChangeRoleRequestMultiError(errors)
	}

	return nil
}

func (m *ChangeRoleRequest) _validateUuid(uuid string) error {
	if matched := _membership_service_uuidPattern.MatchString(uuid); !matched {
		return errors.New("invalid uuid format")
	}

	return nil
}

type ChangeRoleRequestMultiError []error

func (m ChangeRoleRequestMultiError) Error() string {
	msgs := make([]string, 0, len(m))
	for _, err := range m {
		msgs = append(msgs, err.Error())
	}
	return strings.Join(msgs, "; ")
}

func (m ChangeRoleRequestMultiError) AllErrors() []error { return m }

type ChangeRoleRequestValidationError struct {
	field  string
	reason string
	cause  error
	key    bool
}

func (e ChangeRoleRequestValidationError) Field() string { return e.field }

func (e ChangeRoleRequestValidationError) Reason() string { return e.reason }

func (e ChangeRoleRequestValidationError) Cause() error { return e.cause }

func (e ChangeRoleRequestValidationError) Key() bool { return e.key }

func (e ChangeRoleRequestValidationError) ErrorName() string {
	return "ChangeRoleRequestValidationError"
}

func (e ChangeRoleRequestValidationError) Error() string {
	cause := ""
	if e.cause != nil {
		cause = fmt.Sprintf(" | caused by: %v", e.cause)
	}

	key := ""
	if e.key {
		key = "key for "
	}

	return fmt.Sprintf(
		"invalid %sChangeRoleRequest.%s: %s%s",
		key,
		e.field,
		e.reason,
		cause)
}

var _ error = ChangeRoleRequestValidationError{}

var _ interface {
	Field() string
	Reason() string
	Key() bool
	Cause() error
	ErrorName() string
} = ChangeRoleRequestValidationError{}

var _ChangeRoleRequest_Role_NotInLookup = map[MemberRole]struct{}{
	0: {},
	1: {},
}

func (m *ChangeRoleResponse) Validate() error {
	return m.validate(false)
}

func (m *ChangeRoleResponse) ValidateAll() error {
	return m.validate(true)
}

func (m *ChangeRoleResponse) validate(all bool) error {
	if m == nil {
		return nil
	}

	var errors []error

	if all {
		switch v := interface{}(m.GetMember()).(type) {
		case interface{ ValidateAll() error }:
			if err := v.ValidateAll(); err != nil {
				errors = append(errors, ChangeRoleResponseValidationError{
					field:  "Member",
					reason: "embedded message failed validation",
					cause:  err,
				})
			}
		case interface{ Validate() error }:
			if err := v.Validate(); err != nil {
				errors = append(errors, ChangeRoleResponseValidationError{
					field:  "Member",
					reason: "embedded message failed validation",
					cause:  err,
				})
			}
		}
	} else if v, ok := interface{}(m.GetMember()).(interface{ Validate() error }); ok {
		if err := v.Validate(); err != nil {
			return ChangeRoleResponseValidationError{
				field:  "Member",
				reason: "embedded message failed validation",
				cause:  err,
			}
		}
	}

	if len(errors) > 0 {
		return ChangeRoleResponseMultiError(errors)
	}

	return nil
}

type ChangeRoleResponseMultiError []error

func (m ChangeRoleResponseMultiError) Error() string {
	msgs := make([]string, 0, len(m))
	for _, err := range m {
		msgs = append(msgs, err.Error())
	}
	return strings.Join(msgs, "; ")
}

func (m ChangeRoleResponseMultiError) AllErrors() []error { return m }

type ChangeRoleResponseValidationError struct {
	field  string
	reason string
	cause  error
	key    bool
}

func (e ChangeRoleResponseValidationError) Field() string { return e.field }

func (e ChangeRoleResponseValidationError) Reason() string { return e.reason }

func (e ChangeRoleResponseValidationError) Cause() error { return e.cause }

func (e ChangeRoleResponseValidationError) Key() bool { return e.key }

func (e ChangeRoleResponseValidationError) ErrorName() string {
	return "ChangeRoleResponseValidationError"
}

func (e ChangeRoleResponseValidationError) Error() string {
	cause := ""
	if e.cause != nil {
		cause = fmt.Sprintf(" | caused by: %v", e.cause)
	}

	key := ""
	if e.key {
		key = "key for "
	}

	return fmt.Sprintf(
		"invalid %sChangeRoleResponse.%s: %s%s",
		key,
		e.field,
		e.reason,
		cause)
}

var _ error = ChangeRoleResponseValidationError{}

var _ interface {
	Field() string
	Reason() string
	Key() bool
	Cause() error
	ErrorName() string
} = ChangeRoleResponseValidationError{}

func (m *GrantOwnershipRequest) Validate() error {
	return m.validate(false)
}

func (m *GrantOwnershipRequest) ValidateAll() error {
	return m.validate(true)
}

func (m *GrantOwnershipRequest) validate(all bool) error {
	if m == nil {
		return nil
	}

	var errors []error

	if err := m._validateUuid(m.GetCompanyId()); err != nil {
		err = GrantOwnershipRequestValidationError{
			field:  "CompanyId",
			reason: "value must be a valid UUID",
			cause:  err,
		}
		if !all {
			return err
		}
		errors = append(errors, err)
	}

	if err := m._validateUuid(m.GetMemberId()); err != nil {
		err = GrantOwnershipRequestValidationError{
			field:  "MemberId",
			reason: "value must be a valid UUID",
			cause:  err,
		}
		if !all {
			return err
		}
		errors = append(errors, err)
	}

	if m.GetExpectedCompanyVersion() <= 0 {
		err := GrantOwnershipRequestValidationError{
			field:  "ExpectedCompanyVersion",
			reason: "value must be greater than 0",
		}
		if !all {
			return err
		}
		errors = append(errors, err)
	}

	if m.GetExpectedVersion() <= 0 {
		err := GrantOwnershipRequestValidationError{
			field:  "ExpectedVersion",
			reason: "value must be greater than 0",
		}
		if !all {
			return err
		}
		errors = append(errors, err)
	}

	if len(errors) > 0 {
		return GrantOwnershipRequestMultiError(errors)
	}

	return nil
}

func (m *GrantOwnershipRequest) _validateUuid(uuid string) error {
	if matched := _membership_service_uuidPattern.MatchString(uuid); !matched {
		return errors.New("invalid uuid format")
	}

	return nil
}

type GrantOwnershipRequestMultiError []error

func (m GrantOwnershipRequestMultiError) Error() string {
	msgs := make([]string, 0, len(m))
	for _, err := range m {
		msgs = append(msgs, err.Error())
	}
	return strings.Join(msgs, "; ")
}

func (m GrantOwnershipRequestMultiError) AllErrors() []error { return m }

type GrantOwnershipRequestValidationError struct {
	field  string
	reason string
	cause  error
	key    bool
}

func (e GrantOwnershipRequestValidationError) Field() string { return e.field }

func (e GrantOwnershipRequestValidationError) Reason() string { return e.reason }

func (e GrantOwnershipRequestValidationError) Cause() error { return e.cause }

func (e GrantOwnershipRequestValidationError) Key() bool { return e.key }

func (e GrantOwnershipRequestValidationError) ErrorName() string {
	return "GrantOwnershipRequestValidationError"
}

func (e GrantOwnershipRequestValidationError) Error() string {
	cause := ""
	if e.cause != nil {
		cause = fmt.Sprintf(" | caused by: %v", e.cause)
	}

	key := ""
	if e.key {
		key = "key for "
	}

	return fmt.Sprintf(
		"invalid %sGrantOwnershipRequest.%s: %s%s",
		key,
		e.field,
		e.reason,
		cause)
}

var _ error = GrantOwnershipRequestValidationError{}

var _ interface {
	Field() string
	Reason() string
	Key() bool
	Cause() error
	ErrorName() string
} = GrantOwnershipRequestValidationError{}

func (m *GrantOwnershipResponse) Validate() error {
	return m.validate(false)
}

func (m *GrantOwnershipResponse) ValidateAll() error {
	return m.validate(true)
}

func (m *GrantOwnershipResponse) validate(all bool) error {
	if m == nil {
		return nil
	}

	var errors []error

	if all {
		switch v := interface{}(m.GetMember()).(type) {
		case interface{ ValidateAll() error }:
			if err := v.ValidateAll(); err != nil {
				errors = append(errors, GrantOwnershipResponseValidationError{
					field:  "Member",
					reason: "embedded message failed validation",
					cause:  err,
				})
			}
		case interface{ Validate() error }:
			if err := v.Validate(); err != nil {
				errors = append(errors, GrantOwnershipResponseValidationError{
					field:  "Member",
					reason: "embedded message failed validation",
					cause:  err,
				})
			}
		}
	} else if v, ok := interface{}(m.GetMember()).(interface{ Validate() error }); ok {
		if err := v.Validate(); err != nil {
			return GrantOwnershipResponseValidationError{
				field:  "Member",
				reason: "embedded message failed validation",
				cause:  err,
			}
		}
	}

	if len(errors) > 0 {
		return GrantOwnershipResponseMultiError(errors)
	}

	return nil
}

type GrantOwnershipResponseMultiError []error

func (m GrantOwnershipResponseMultiError) Error() string {
	msgs := make([]string, 0, len(m))
	for _, err := range m {
		msgs = append(msgs, err.Error())
	}
	return strings.Join(msgs, "; ")
}

func (m GrantOwnershipResponseMultiError) AllErrors() []error { return m }

type GrantOwnershipResponseValidationError struct {
	field  string
	reason string
	cause  error
	key    bool
}

func (e GrantOwnershipResponseValidationError) Field() string { return e.field }

func (e GrantOwnershipResponseValidationError) Reason() string { return e.reason }

func (e GrantOwnershipResponseValidationError) Cause() error { return e.cause }

func (e GrantOwnershipResponseValidationError) Key() bool { return e.key }

func (e GrantOwnershipResponseValidationError) ErrorName() string {
	return "GrantOwnershipResponseValidationError"
}

func (e GrantOwnershipResponseValidationError) Error() string {
	cause := ""
	if e.cause != nil {
		cause = fmt.Sprintf(" | caused by: %v", e.cause)
	}

	key := ""
	if e.key {
		key = "key for "
	}

	return fmt.Sprintf(
		"invalid %sGrantOwnershipResponse.%s: %s%s",
		key,
		e.field,
		e.reason,
		cause)
}

var _ error = GrantOwnershipResponseValidationError{}

var _ interface {
	Field() string
	Reason() string
	Key() bool
	Cause() error
	ErrorName() string
} = GrantOwnershipResponseValidationError{}

func (m *SuspendMemberRequest) Validate() error {
	return m.validate(false)
}

func (m *SuspendMemberRequest) ValidateAll() error {
	return m.validate(true)
}

func (m *SuspendMemberRequest) validate(all bool) error {
	if m == nil {
		return nil
	}

	var errors []error

	if err := m._validateUuid(m.GetCompanyId()); err != nil {
		err = SuspendMemberRequestValidationError{
			field:  "CompanyId",
			reason: "value must be a valid UUID",
			cause:  err,
		}
		if !all {
			return err
		}
		errors = append(errors, err)
	}

	if err := m._validateUuid(m.GetMemberId()); err != nil {
		err = SuspendMemberRequestValidationError{
			field:  "MemberId",
			reason: "value must be a valid UUID",
			cause:  err,
		}
		if !all {
			return err
		}
		errors = append(errors, err)
	}

	if m.GetExpectedCompanyVersion() <= 0 {
		err := SuspendMemberRequestValidationError{
			field:  "ExpectedCompanyVersion",
			reason: "value must be greater than 0",
		}
		if !all {
			return err
		}
		errors = append(errors, err)
	}

	if m.GetExpectedVersion() <= 0 {
		err := SuspendMemberRequestValidationError{
			field:  "ExpectedVersion",
			reason: "value must be greater than 0",
		}
		if !all {
			return err
		}
		errors = append(errors, err)
	}

	if len(errors) > 0 {
		return SuspendMemberRequestMultiError(errors)
	}

	return nil
}

func (m *SuspendMemberRequest) _validateUuid(uuid string) error {
	if matched := _membership_service_uuidPattern.MatchString(uuid); !matched {
		return errors.New("invalid uuid format")
	}

	return nil
}

type SuspendMemberRequestMultiError []error

func (m SuspendMemberRequestMultiError) Error() string {
	msgs := make([]string, 0, len(m))
	for _, err := range m {
		msgs = append(msgs, err.Error())
	}
	return strings.Join(msgs, "; ")
}

func (m SuspendMemberRequestMultiError) AllErrors() []error { return m }

type SuspendMemberRequestValidationError struct {
	field  string
	reason string
	cause  error
	key    bool
}

func (e SuspendMemberRequestValidationError) Field() string { return e.field }

func (e SuspendMemberRequestValidationError) Reason() string { return e.reason }

func (e SuspendMemberRequestValidationError) Cause() error { return e.cause }

func (e SuspendMemberRequestValidationError) Key() bool { return e.key }

func (e SuspendMemberRequestValidationError) ErrorName() string {
	return "SuspendMemberRequestValidationError"
}

func (e SuspendMemberRequestValidationError) Error() string {
	cause := ""
	if e.cause != nil {
		cause = fmt.Sprintf(" | caused by: %v", e.cause)
	}

	key := ""
	if e.key {
		key = "key for "
	}

	return fmt.Sprintf(
		"invalid %sSuspendMemberRequest.%s: %s%s",
		key,
		e.field,
		e.reason,
		cause)
}

var _ error = SuspendMemberRequestValidationError{}

var _ interface {
	Field() string
	Reason() string
	Key() bool
	Cause() error
	ErrorName() string
} = SuspendMemberRequestValidationError{}

func (m *SuspendMemberResponse) Validate() error {
	return m.validate(false)
}

func (m *SuspendMemberResponse) ValidateAll() error {
	return m.validate(true)
}

func (m *SuspendMemberResponse) validate(all bool) error {
	if m == nil {
		return nil
	}

	var errors []error

	if all {
		switch v := interface{}(m.GetMember()).(type) {
		case interface{ ValidateAll() error }:
			if err := v.ValidateAll(); err != nil {
				errors = append(errors, SuspendMemberResponseValidationError{
					field:  "Member",
					reason: "embedded message failed validation",
					cause:  err,
				})
			}
		case interface{ Validate() error }:
			if err := v.Validate(); err != nil {
				errors = append(errors, SuspendMemberResponseValidationError{
					field:  "Member",
					reason: "embedded message failed validation",
					cause:  err,
				})
			}
		}
	} else if v, ok := interface{}(m.GetMember()).(interface{ Validate() error }); ok {
		if err := v.Validate(); err != nil {
			return SuspendMemberResponseValidationError{
				field:  "Member",
				reason: "embedded message failed validation",
				cause:  err,
			}
		}
	}

	if len(errors) > 0 {
		return SuspendMemberResponseMultiError(errors)
	}

	return nil
}

type SuspendMemberResponseMultiError []error

func (m SuspendMemberResponseMultiError) Error() string {
	msgs := make([]string, 0, len(m))
	for _, err := range m {
		msgs = append(msgs, err.Error())
	}
	return strings.Join(msgs, "; ")
}

func (m SuspendMemberResponseMultiError) AllErrors() []error { return m }

type SuspendMemberResponseValidationError struct {
	field  string
	reason string
	cause  error
	key    bool
}

func (e SuspendMemberResponseValidationError) Field() string { return e.field }

func (e SuspendMemberResponseValidationError) Reason() string { return e.reason }

func (e SuspendMemberResponseValidationError) Cause() error { return e.cause }

func (e SuspendMemberResponseValidationError) Key() bool { return e.key }

func (e SuspendMemberResponseValidationError) ErrorName() string {
	return "SuspendMemberResponseValidationError"
}

func (e SuspendMemberResponseValidationError) Error() string {
	cause := ""
	if e.cause != nil {
		cause = fmt.Sprintf(" | caused by: %v", e.cause)
	}

	key := ""
	if e.key {
		key = "key for "
	}

	return fmt.Sprintf(
		"invalid %sSuspendMemberResponse.%s: %s%s",
		key,
		e.field,
		e.reason,
		cause)
}

var _ error = SuspendMemberResponseValidationError{}

var _ interface {
	Field() string
	Reason() string
	Key() bool
	Cause() error
	ErrorName() string
} = SuspendMemberResponseValidationError{}

func (m *RestoreMemberRequest) Validate() error {
	return m.validate(false)
}

func (m *RestoreMemberRequest) ValidateAll() error {
	return m.validate(true)
}

func (m *RestoreMemberRequest) validate(all bool) error {
	if m == nil {
		return nil
	}

	var errors []error

	if err := m._validateUuid(m.GetCompanyId()); err != nil {
		err = RestoreMemberRequestValidationError{
			field:  "CompanyId",
			reason: "value must be a valid UUID",
			cause:  err,
		}
		if !all {
			return err
		}
		errors = append(errors, err)
	}

	if err := m._validateUuid(m.GetMemberId()); err != nil {
		err = RestoreMemberRequestValidationError{
			field:  "MemberId",
			reason: "value must be a valid UUID",
			cause:  err,
		}
		if !all {
			return err
		}
		errors = append(errors, err)
	}

	if m.GetExpectedCompanyVersion() <= 0 {
		err := RestoreMemberRequestValidationError{
			field:  "ExpectedCompanyVersion",
			reason: "value must be greater than 0",
		}
		if !all {
			return err
		}
		errors = append(errors, err)
	}

	if m.GetExpectedVersion() <= 0 {
		err := RestoreMemberRequestValidationError{
			field:  "ExpectedVersion",
			reason: "value must be greater than 0",
		}
		if !all {
			return err
		}
		errors = append(errors, err)
	}

	if len(errors) > 0 {
		return RestoreMemberRequestMultiError(errors)
	}

	return nil
}

func (m *RestoreMemberRequest) _validateUuid(uuid string) error {
	if matched := _membership_service_uuidPattern.MatchString(uuid); !matched {
		return errors.New("invalid uuid format")
	}

	return nil
}

type RestoreMemberRequestMultiError []error

func (m RestoreMemberRequestMultiError) Error() string {
	msgs := make([]string, 0, len(m))
	for _, err := range m {
		msgs = append(msgs, err.Error())
	}
	return strings.Join(msgs, "; ")
}

func (m RestoreMemberRequestMultiError) AllErrors() []error { return m }

type RestoreMemberRequestValidationError struct {
	field  string
	reason string
	cause  error
	key    bool
}

func (e RestoreMemberRequestValidationError) Field() string { return e.field }

func (e RestoreMemberRequestValidationError) Reason() string { return e.reason }

func (e RestoreMemberRequestValidationError) Cause() error { return e.cause }

func (e RestoreMemberRequestValidationError) Key() bool { return e.key }

func (e RestoreMemberRequestValidationError) ErrorName() string {
	return "RestoreMemberRequestValidationError"
}

func (e RestoreMemberRequestValidationError) Error() string {
	cause := ""
	if e.cause != nil {
		cause = fmt.Sprintf(" | caused by: %v", e.cause)
	}

	key := ""
	if e.key {
		key = "key for "
	}

	return fmt.Sprintf(
		"invalid %sRestoreMemberRequest.%s: %s%s",
		key,
		e.field,
		e.reason,
		cause)
}

var _ error = RestoreMemberRequestValidationError{}

var _ interface {
	Field() string
	Reason() string
	Key() bool
	Cause() error
	ErrorName() string
} = RestoreMemberRequestValidationError{}

func (m *RestoreMemberResponse) Validate() error {
	return m.validate(false)
}

func (m *RestoreMemberResponse) ValidateAll() error {
	return m.validate(true)
}

func (m *RestoreMemberResponse) validate(all bool) error {
	if m == nil {
		return nil
	}

	var errors []error

	if all {
		switch v := interface{}(m.GetMember()).(type) {
		case interface{ ValidateAll() error }:
			if err := v.ValidateAll(); err != nil {
				errors = append(errors, RestoreMemberResponseValidationError{
					field:  "Member",
					reason: "embedded message failed validation",
					cause:  err,
				})
			}
		case interface{ Validate() error }:
			if err := v.Validate(); err != nil {
				errors = append(errors, RestoreMemberResponseValidationError{
					field:  "Member",
					reason: "embedded message failed validation",
					cause:  err,
				})
			}
		}
	} else if v, ok := interface{}(m.GetMember()).(interface{ Validate() error }); ok {
		if err := v.Validate(); err != nil {
			return RestoreMemberResponseValidationError{
				field:  "Member",
				reason: "embedded message failed validation",
				cause:  err,
			}
		}
	}

	if len(errors) > 0 {
		return RestoreMemberResponseMultiError(errors)
	}

	return nil
}

type RestoreMemberResponseMultiError []error

func (m RestoreMemberResponseMultiError) Error() string {
	msgs := make([]string, 0, len(m))
	for _, err := range m {
		msgs = append(msgs, err.Error())
	}
	return strings.Join(msgs, "; ")
}

func (m RestoreMemberResponseMultiError) AllErrors() []error { return m }

type RestoreMemberResponseValidationError struct {
	field  string
	reason string
	cause  error
	key    bool
}

func (e RestoreMemberResponseValidationError) Field() string { return e.field }

func (e RestoreMemberResponseValidationError) Reason() string { return e.reason }

func (e RestoreMemberResponseValidationError) Cause() error { return e.cause }

func (e RestoreMemberResponseValidationError) Key() bool { return e.key }

func (e RestoreMemberResponseValidationError) ErrorName() string {
	return "RestoreMemberResponseValidationError"
}

func (e RestoreMemberResponseValidationError) Error() string {
	cause := ""
	if e.cause != nil {
		cause = fmt.Sprintf(" | caused by: %v", e.cause)
	}

	key := ""
	if e.key {
		key = "key for "
	}

	return fmt.Sprintf(
		"invalid %sRestoreMemberResponse.%s: %s%s",
		key,
		e.field,
		e.reason,
		cause)
}

var _ error = RestoreMemberResponseValidationError{}

var _ interface {
	Field() string
	Reason() string
	Key() bool
	Cause() error
	ErrorName() string
} = RestoreMemberResponseValidationError{}

func (m *RemoveMemberRequest) Validate() error {
	return m.validate(false)
}

func (m *RemoveMemberRequest) ValidateAll() error {
	return m.validate(true)
}

func (m *RemoveMemberRequest) validate(all bool) error {
	if m == nil {
		return nil
	}

	var errors []error

	if err := m._validateUuid(m.GetCompanyId()); err != nil {
		err = RemoveMemberRequestValidationError{
			field:  "CompanyId",
			reason: "value must be a valid UUID",
			cause:  err,
		}
		if !all {
			return err
		}
		errors = append(errors, err)
	}

	if err := m._validateUuid(m.GetMemberId()); err != nil {
		err = RemoveMemberRequestValidationError{
			field:  "MemberId",
			reason: "value must be a valid UUID",
			cause:  err,
		}
		if !all {
			return err
		}
		errors = append(errors, err)
	}

	if m.GetExpectedCompanyVersion() <= 0 {
		err := RemoveMemberRequestValidationError{
			field:  "ExpectedCompanyVersion",
			reason: "value must be greater than 0",
		}
		if !all {
			return err
		}
		errors = append(errors, err)
	}

	if m.GetExpectedVersion() <= 0 {
		err := RemoveMemberRequestValidationError{
			field:  "ExpectedVersion",
			reason: "value must be greater than 0",
		}
		if !all {
			return err
		}
		errors = append(errors, err)
	}

	if len(errors) > 0 {
		return RemoveMemberRequestMultiError(errors)
	}

	return nil
}

func (m *RemoveMemberRequest) _validateUuid(uuid string) error {
	if matched := _membership_service_uuidPattern.MatchString(uuid); !matched {
		return errors.New("invalid uuid format")
	}

	return nil
}

type RemoveMemberRequestMultiError []error

func (m RemoveMemberRequestMultiError) Error() string {
	msgs := make([]string, 0, len(m))
	for _, err := range m {
		msgs = append(msgs, err.Error())
	}
	return strings.Join(msgs, "; ")
}

func (m RemoveMemberRequestMultiError) AllErrors() []error { return m }

type RemoveMemberRequestValidationError struct {
	field  string
	reason string
	cause  error
	key    bool
}

func (e RemoveMemberRequestValidationError) Field() string { return e.field }

func (e RemoveMemberRequestValidationError) Reason() string { return e.reason }

func (e RemoveMemberRequestValidationError) Cause() error { return e.cause }

func (e RemoveMemberRequestValidationError) Key() bool { return e.key }

func (e RemoveMemberRequestValidationError) ErrorName() string {
	return "RemoveMemberRequestValidationError"
}

func (e RemoveMemberRequestValidationError) Error() string {
	cause := ""
	if e.cause != nil {
		cause = fmt.Sprintf(" | caused by: %v", e.cause)
	}

	key := ""
	if e.key {
		key = "key for "
	}

	return fmt.Sprintf(
		"invalid %sRemoveMemberRequest.%s: %s%s",
		key,
		e.field,
		e.reason,
		cause)
}

var _ error = RemoveMemberRequestValidationError{}

var _ interface {
	Field() string
	Reason() string
	Key() bool
	Cause() error
	ErrorName() string
} = RemoveMemberRequestValidationError{}

func (m *RemoveMemberResponse) Validate() error {
	return m.validate(false)
}

func (m *RemoveMemberResponse) ValidateAll() error {
	return m.validate(true)
}

func (m *RemoveMemberResponse) validate(all bool) error {
	if m == nil {
		return nil
	}

	var errors []error

	if all {
		switch v := interface{}(m.GetMember()).(type) {
		case interface{ ValidateAll() error }:
			if err := v.ValidateAll(); err != nil {
				errors = append(errors, RemoveMemberResponseValidationError{
					field:  "Member",
					reason: "embedded message failed validation",
					cause:  err,
				})
			}
		case interface{ Validate() error }:
			if err := v.Validate(); err != nil {
				errors = append(errors, RemoveMemberResponseValidationError{
					field:  "Member",
					reason: "embedded message failed validation",
					cause:  err,
				})
			}
		}
	} else if v, ok := interface{}(m.GetMember()).(interface{ Validate() error }); ok {
		if err := v.Validate(); err != nil {
			return RemoveMemberResponseValidationError{
				field:  "Member",
				reason: "embedded message failed validation",
				cause:  err,
			}
		}
	}

	if len(errors) > 0 {
		return RemoveMemberResponseMultiError(errors)
	}

	return nil
}

type RemoveMemberResponseMultiError []error

func (m RemoveMemberResponseMultiError) Error() string {
	msgs := make([]string, 0, len(m))
	for _, err := range m {
		msgs = append(msgs, err.Error())
	}
	return strings.Join(msgs, "; ")
}

func (m RemoveMemberResponseMultiError) AllErrors() []error { return m }

type RemoveMemberResponseValidationError struct {
	field  string
	reason string
	cause  error
	key    bool
}

func (e RemoveMemberResponseValidationError) Field() string { return e.field }

func (e RemoveMemberResponseValidationError) Reason() string { return e.reason }

func (e RemoveMemberResponseValidationError) Cause() error { return e.cause }

func (e RemoveMemberResponseValidationError) Key() bool { return e.key }

func (e RemoveMemberResponseValidationError) ErrorName() string {
	return "RemoveMemberResponseValidationError"
}

func (e RemoveMemberResponseValidationError) Error() string {
	cause := ""
	if e.cause != nil {
		cause = fmt.Sprintf(" | caused by: %v", e.cause)
	}

	key := ""
	if e.key {
		key = "key for "
	}

	return fmt.Sprintf(
		"invalid %sRemoveMemberResponse.%s: %s%s",
		key,
		e.field,
		e.reason,
		cause)
}

var _ error = RemoveMemberResponseValidationError{}

var _ interface {
	Field() string
	Reason() string
	Key() bool
	Cause() error
	ErrorName() string
} = RemoveMemberResponseValidationError{}

func (m *LeaveCompanyRequest) Validate() error {
	return m.validate(false)
}

func (m *LeaveCompanyRequest) ValidateAll() error {
	return m.validate(true)
}

func (m *LeaveCompanyRequest) validate(all bool) error {
	if m == nil {
		return nil
	}

	var errors []error

	if err := m._validateUuid(m.GetCompanyId()); err != nil {
		err = LeaveCompanyRequestValidationError{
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
		err := LeaveCompanyRequestValidationError{
			field:  "ExpectedCompanyVersion",
			reason: "value must be greater than 0",
		}
		if !all {
			return err
		}
		errors = append(errors, err)
	}

	if m.GetExpectedMemberVersion() <= 0 {
		err := LeaveCompanyRequestValidationError{
			field:  "ExpectedMemberVersion",
			reason: "value must be greater than 0",
		}
		if !all {
			return err
		}
		errors = append(errors, err)
	}

	if len(errors) > 0 {
		return LeaveCompanyRequestMultiError(errors)
	}

	return nil
}

func (m *LeaveCompanyRequest) _validateUuid(uuid string) error {
	if matched := _membership_service_uuidPattern.MatchString(uuid); !matched {
		return errors.New("invalid uuid format")
	}

	return nil
}

type LeaveCompanyRequestMultiError []error

func (m LeaveCompanyRequestMultiError) Error() string {
	msgs := make([]string, 0, len(m))
	for _, err := range m {
		msgs = append(msgs, err.Error())
	}
	return strings.Join(msgs, "; ")
}

func (m LeaveCompanyRequestMultiError) AllErrors() []error { return m }

type LeaveCompanyRequestValidationError struct {
	field  string
	reason string
	cause  error
	key    bool
}

func (e LeaveCompanyRequestValidationError) Field() string { return e.field }

func (e LeaveCompanyRequestValidationError) Reason() string { return e.reason }

func (e LeaveCompanyRequestValidationError) Cause() error { return e.cause }

func (e LeaveCompanyRequestValidationError) Key() bool { return e.key }

func (e LeaveCompanyRequestValidationError) ErrorName() string {
	return "LeaveCompanyRequestValidationError"
}

func (e LeaveCompanyRequestValidationError) Error() string {
	cause := ""
	if e.cause != nil {
		cause = fmt.Sprintf(" | caused by: %v", e.cause)
	}

	key := ""
	if e.key {
		key = "key for "
	}

	return fmt.Sprintf(
		"invalid %sLeaveCompanyRequest.%s: %s%s",
		key,
		e.field,
		e.reason,
		cause)
}

var _ error = LeaveCompanyRequestValidationError{}

var _ interface {
	Field() string
	Reason() string
	Key() bool
	Cause() error
	ErrorName() string
} = LeaveCompanyRequestValidationError{}

func (m *LeaveCompanyResponse) Validate() error {
	return m.validate(false)
}

func (m *LeaveCompanyResponse) ValidateAll() error {
	return m.validate(true)
}

func (m *LeaveCompanyResponse) validate(all bool) error {
	if m == nil {
		return nil
	}

	var errors []error

	if all {
		switch v := interface{}(m.GetMember()).(type) {
		case interface{ ValidateAll() error }:
			if err := v.ValidateAll(); err != nil {
				errors = append(errors, LeaveCompanyResponseValidationError{
					field:  "Member",
					reason: "embedded message failed validation",
					cause:  err,
				})
			}
		case interface{ Validate() error }:
			if err := v.Validate(); err != nil {
				errors = append(errors, LeaveCompanyResponseValidationError{
					field:  "Member",
					reason: "embedded message failed validation",
					cause:  err,
				})
			}
		}
	} else if v, ok := interface{}(m.GetMember()).(interface{ Validate() error }); ok {
		if err := v.Validate(); err != nil {
			return LeaveCompanyResponseValidationError{
				field:  "Member",
				reason: "embedded message failed validation",
				cause:  err,
			}
		}
	}

	if len(errors) > 0 {
		return LeaveCompanyResponseMultiError(errors)
	}

	return nil
}

type LeaveCompanyResponseMultiError []error

func (m LeaveCompanyResponseMultiError) Error() string {
	msgs := make([]string, 0, len(m))
	for _, err := range m {
		msgs = append(msgs, err.Error())
	}
	return strings.Join(msgs, "; ")
}

func (m LeaveCompanyResponseMultiError) AllErrors() []error { return m }

type LeaveCompanyResponseValidationError struct {
	field  string
	reason string
	cause  error
	key    bool
}

func (e LeaveCompanyResponseValidationError) Field() string { return e.field }

func (e LeaveCompanyResponseValidationError) Reason() string { return e.reason }

func (e LeaveCompanyResponseValidationError) Cause() error { return e.cause }

func (e LeaveCompanyResponseValidationError) Key() bool { return e.key }

func (e LeaveCompanyResponseValidationError) ErrorName() string {
	return "LeaveCompanyResponseValidationError"
}

func (e LeaveCompanyResponseValidationError) Error() string {
	cause := ""
	if e.cause != nil {
		cause = fmt.Sprintf(" | caused by: %v", e.cause)
	}

	key := ""
	if e.key {
		key = "key for "
	}

	return fmt.Sprintf(
		"invalid %sLeaveCompanyResponse.%s: %s%s",
		key,
		e.field,
		e.reason,
		cause)
}

var _ error = LeaveCompanyResponseValidationError{}

var _ interface {
	Field() string
	Reason() string
	Key() bool
	Cause() error
	ErrorName() string
} = LeaveCompanyResponseValidationError{}

func (m *ListMembersRequest) Validate() error {
	return m.validate(false)
}

func (m *ListMembersRequest) ValidateAll() error {
	return m.validate(true)
}

func (m *ListMembersRequest) validate(all bool) error {
	if m == nil {
		return nil
	}

	var errors []error

	if err := m._validateUuid(m.GetCompanyId()); err != nil {
		err = ListMembersRequestValidationError{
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
		err := ListMembersRequestValidationError{
			field:  "Statuses",
			reason: "value must contain at least 1 item(s)",
		}
		if !all {
			return err
		}
		errors = append(errors, err)
	}

	_ListMembersRequest_Statuses_Unique := make(map[MemberStatus]struct{}, len(m.GetStatuses()))

	for idx, item := range m.GetStatuses() {
		_, _ = idx, item

		if _, exists := _ListMembersRequest_Statuses_Unique[item]; exists {
			err := ListMembersRequestValidationError{
				field:  fmt.Sprintf("Statuses[%v]", idx),
				reason: "repeated value must contain unique items",
			}
			if !all {
				return err
			}
			errors = append(errors, err)
		} else {
			_ListMembersRequest_Statuses_Unique[item] = struct{}{}
		}

		if _, ok := _ListMembersRequest_Statuses_NotInLookup[item]; ok {
			err := ListMembersRequestValidationError{
				field:  fmt.Sprintf("Statuses[%v]", idx),
				reason: "value must not be in list [0]",
			}
			if !all {
				return err
			}
			errors = append(errors, err)
		}

		if _, ok := MemberStatus_name[int32(item)]; !ok {
			err := ListMembersRequestValidationError{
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
		err := ListMembersRequestValidationError{
			field:  "PageSize",
			reason: "value must be inside range [1, 100]",
		}
		if !all {
			return err
		}
		errors = append(errors, err)
	}

	if len(errors) > 0 {
		return ListMembersRequestMultiError(errors)
	}

	return nil
}

func (m *ListMembersRequest) _validateUuid(uuid string) error {
	if matched := _membership_service_uuidPattern.MatchString(uuid); !matched {
		return errors.New("invalid uuid format")
	}

	return nil
}

type ListMembersRequestMultiError []error

func (m ListMembersRequestMultiError) Error() string {
	msgs := make([]string, 0, len(m))
	for _, err := range m {
		msgs = append(msgs, err.Error())
	}
	return strings.Join(msgs, "; ")
}

func (m ListMembersRequestMultiError) AllErrors() []error { return m }

type ListMembersRequestValidationError struct {
	field  string
	reason string
	cause  error
	key    bool
}

func (e ListMembersRequestValidationError) Field() string { return e.field }

func (e ListMembersRequestValidationError) Reason() string { return e.reason }

func (e ListMembersRequestValidationError) Cause() error { return e.cause }

func (e ListMembersRequestValidationError) Key() bool { return e.key }

func (e ListMembersRequestValidationError) ErrorName() string {
	return "ListMembersRequestValidationError"
}

func (e ListMembersRequestValidationError) Error() string {
	cause := ""
	if e.cause != nil {
		cause = fmt.Sprintf(" | caused by: %v", e.cause)
	}

	key := ""
	if e.key {
		key = "key for "
	}

	return fmt.Sprintf(
		"invalid %sListMembersRequest.%s: %s%s",
		key,
		e.field,
		e.reason,
		cause)
}

var _ error = ListMembersRequestValidationError{}

var _ interface {
	Field() string
	Reason() string
	Key() bool
	Cause() error
	ErrorName() string
} = ListMembersRequestValidationError{}

var _ListMembersRequest_Statuses_NotInLookup = map[MemberStatus]struct{}{
	0: {},
}

func (m *ListMembersResponse) Validate() error {
	return m.validate(false)
}

func (m *ListMembersResponse) ValidateAll() error {
	return m.validate(true)
}

func (m *ListMembersResponse) validate(all bool) error {
	if m == nil {
		return nil
	}

	var errors []error

	for idx, item := range m.GetMembers() {
		_, _ = idx, item

		if all {
			switch v := interface{}(item).(type) {
			case interface{ ValidateAll() error }:
				if err := v.ValidateAll(); err != nil {
					errors = append(errors, ListMembersResponseValidationError{
						field:  fmt.Sprintf("Members[%v]", idx),
						reason: "embedded message failed validation",
						cause:  err,
					})
				}
			case interface{ Validate() error }:
				if err := v.Validate(); err != nil {
					errors = append(errors, ListMembersResponseValidationError{
						field:  fmt.Sprintf("Members[%v]", idx),
						reason: "embedded message failed validation",
						cause:  err,
					})
				}
			}
		} else if v, ok := interface{}(item).(interface{ Validate() error }); ok {
			if err := v.Validate(); err != nil {
				return ListMembersResponseValidationError{
					field:  fmt.Sprintf("Members[%v]", idx),
					reason: "embedded message failed validation",
					cause:  err,
				}
			}
		}

	}

	if len(errors) > 0 {
		return ListMembersResponseMultiError(errors)
	}

	return nil
}

type ListMembersResponseMultiError []error

func (m ListMembersResponseMultiError) Error() string {
	msgs := make([]string, 0, len(m))
	for _, err := range m {
		msgs = append(msgs, err.Error())
	}
	return strings.Join(msgs, "; ")
}

func (m ListMembersResponseMultiError) AllErrors() []error { return m }

type ListMembersResponseValidationError struct {
	field  string
	reason string
	cause  error
	key    bool
}

func (e ListMembersResponseValidationError) Field() string { return e.field }

func (e ListMembersResponseValidationError) Reason() string { return e.reason }

func (e ListMembersResponseValidationError) Cause() error { return e.cause }

func (e ListMembersResponseValidationError) Key() bool { return e.key }

func (e ListMembersResponseValidationError) ErrorName() string {
	return "ListMembersResponseValidationError"
}

func (e ListMembersResponseValidationError) Error() string {
	cause := ""
	if e.cause != nil {
		cause = fmt.Sprintf(" | caused by: %v", e.cause)
	}

	key := ""
	if e.key {
		key = "key for "
	}

	return fmt.Sprintf(
		"invalid %sListMembersResponse.%s: %s%s",
		key,
		e.field,
		e.reason,
		cause)
}

var _ error = ListMembersResponseValidationError{}

var _ interface {
	Field() string
	Reason() string
	Key() bool
	Cause() error
	ErrorName() string
} = ListMembersResponseValidationError{}

func (m *ListInvitationsRequest) Validate() error {
	return m.validate(false)
}

func (m *ListInvitationsRequest) ValidateAll() error {
	return m.validate(true)
}

func (m *ListInvitationsRequest) validate(all bool) error {
	if m == nil {
		return nil
	}

	var errors []error

	if err := m._validateUuid(m.GetCompanyId()); err != nil {
		err = ListInvitationsRequestValidationError{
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
		err := ListInvitationsRequestValidationError{
			field:  "Statuses",
			reason: "value must contain at least 1 item(s)",
		}
		if !all {
			return err
		}
		errors = append(errors, err)
	}

	_ListInvitationsRequest_Statuses_Unique := make(map[InvitationStatus]struct{}, len(m.GetStatuses()))

	for idx, item := range m.GetStatuses() {
		_, _ = idx, item

		if _, exists := _ListInvitationsRequest_Statuses_Unique[item]; exists {
			err := ListInvitationsRequestValidationError{
				field:  fmt.Sprintf("Statuses[%v]", idx),
				reason: "repeated value must contain unique items",
			}
			if !all {
				return err
			}
			errors = append(errors, err)
		} else {
			_ListInvitationsRequest_Statuses_Unique[item] = struct{}{}
		}

		if _, ok := _ListInvitationsRequest_Statuses_NotInLookup[item]; ok {
			err := ListInvitationsRequestValidationError{
				field:  fmt.Sprintf("Statuses[%v]", idx),
				reason: "value must not be in list [0]",
			}
			if !all {
				return err
			}
			errors = append(errors, err)
		}

		if _, ok := InvitationStatus_name[int32(item)]; !ok {
			err := ListInvitationsRequestValidationError{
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
		err := ListInvitationsRequestValidationError{
			field:  "PageSize",
			reason: "value must be inside range [1, 100]",
		}
		if !all {
			return err
		}
		errors = append(errors, err)
	}

	if len(errors) > 0 {
		return ListInvitationsRequestMultiError(errors)
	}

	return nil
}

func (m *ListInvitationsRequest) _validateUuid(uuid string) error {
	if matched := _membership_service_uuidPattern.MatchString(uuid); !matched {
		return errors.New("invalid uuid format")
	}

	return nil
}

type ListInvitationsRequestMultiError []error

func (m ListInvitationsRequestMultiError) Error() string {
	msgs := make([]string, 0, len(m))
	for _, err := range m {
		msgs = append(msgs, err.Error())
	}
	return strings.Join(msgs, "; ")
}

func (m ListInvitationsRequestMultiError) AllErrors() []error { return m }

type ListInvitationsRequestValidationError struct {
	field  string
	reason string
	cause  error
	key    bool
}

func (e ListInvitationsRequestValidationError) Field() string { return e.field }

func (e ListInvitationsRequestValidationError) Reason() string { return e.reason }

func (e ListInvitationsRequestValidationError) Cause() error { return e.cause }

func (e ListInvitationsRequestValidationError) Key() bool { return e.key }

func (e ListInvitationsRequestValidationError) ErrorName() string {
	return "ListInvitationsRequestValidationError"
}

func (e ListInvitationsRequestValidationError) Error() string {
	cause := ""
	if e.cause != nil {
		cause = fmt.Sprintf(" | caused by: %v", e.cause)
	}

	key := ""
	if e.key {
		key = "key for "
	}

	return fmt.Sprintf(
		"invalid %sListInvitationsRequest.%s: %s%s",
		key,
		e.field,
		e.reason,
		cause)
}

var _ error = ListInvitationsRequestValidationError{}

var _ interface {
	Field() string
	Reason() string
	Key() bool
	Cause() error
	ErrorName() string
} = ListInvitationsRequestValidationError{}

var _ListInvitationsRequest_Statuses_NotInLookup = map[InvitationStatus]struct{}{
	0: {},
}

func (m *ListInvitationsResponse) Validate() error {
	return m.validate(false)
}

func (m *ListInvitationsResponse) ValidateAll() error {
	return m.validate(true)
}

func (m *ListInvitationsResponse) validate(all bool) error {
	if m == nil {
		return nil
	}

	var errors []error

	for idx, item := range m.GetInvitations() {
		_, _ = idx, item

		if all {
			switch v := interface{}(item).(type) {
			case interface{ ValidateAll() error }:
				if err := v.ValidateAll(); err != nil {
					errors = append(errors, ListInvitationsResponseValidationError{
						field:  fmt.Sprintf("Invitations[%v]", idx),
						reason: "embedded message failed validation",
						cause:  err,
					})
				}
			case interface{ Validate() error }:
				if err := v.Validate(); err != nil {
					errors = append(errors, ListInvitationsResponseValidationError{
						field:  fmt.Sprintf("Invitations[%v]", idx),
						reason: "embedded message failed validation",
						cause:  err,
					})
				}
			}
		} else if v, ok := interface{}(item).(interface{ Validate() error }); ok {
			if err := v.Validate(); err != nil {
				return ListInvitationsResponseValidationError{
					field:  fmt.Sprintf("Invitations[%v]", idx),
					reason: "embedded message failed validation",
					cause:  err,
				}
			}
		}

	}

	if len(errors) > 0 {
		return ListInvitationsResponseMultiError(errors)
	}

	return nil
}

type ListInvitationsResponseMultiError []error

func (m ListInvitationsResponseMultiError) Error() string {
	msgs := make([]string, 0, len(m))
	for _, err := range m {
		msgs = append(msgs, err.Error())
	}
	return strings.Join(msgs, "; ")
}

func (m ListInvitationsResponseMultiError) AllErrors() []error { return m }

type ListInvitationsResponseValidationError struct {
	field  string
	reason string
	cause  error
	key    bool
}

func (e ListInvitationsResponseValidationError) Field() string { return e.field }

func (e ListInvitationsResponseValidationError) Reason() string { return e.reason }

func (e ListInvitationsResponseValidationError) Cause() error { return e.cause }

func (e ListInvitationsResponseValidationError) Key() bool { return e.key }

func (e ListInvitationsResponseValidationError) ErrorName() string {
	return "ListInvitationsResponseValidationError"
}

func (e ListInvitationsResponseValidationError) Error() string {
	cause := ""
	if e.cause != nil {
		cause = fmt.Sprintf(" | caused by: %v", e.cause)
	}

	key := ""
	if e.key {
		key = "key for "
	}

	return fmt.Sprintf(
		"invalid %sListInvitationsResponse.%s: %s%s",
		key,
		e.field,
		e.reason,
		cause)
}

var _ error = ListInvitationsResponseValidationError{}

var _ interface {
	Field() string
	Reason() string
	Key() bool
	Cause() error
	ErrorName() string
} = ListInvitationsResponseValidationError{}
