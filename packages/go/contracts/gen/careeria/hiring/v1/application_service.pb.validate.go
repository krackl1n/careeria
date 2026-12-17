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

var _application_service_uuidPattern = regexp.MustCompile("^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$")

func (m *ApplyVacancyRequest) Validate() error {
	return m.validate(false)
}

func (m *ApplyVacancyRequest) ValidateAll() error {
	return m.validate(true)
}

func (m *ApplyVacancyRequest) validate(all bool) error {
	if m == nil {
		return nil
	}

	var errors []error

	if err := m._validateUuid(m.GetVacancyId()); err != nil {
		err = ApplyVacancyRequestValidationError{
			field:  "VacancyId",
			reason: "value must be a valid UUID",
			cause:  err,
		}
		if !all {
			return err
		}
		errors = append(errors, err)
	}

	if err := m._validateUuid(m.GetCandidateId()); err != nil {
		err = ApplyVacancyRequestValidationError{
			field:  "CandidateId",
			reason: "value must be a valid UUID",
			cause:  err,
		}
		if !all {
			return err
		}
		errors = append(errors, err)
	}

	if len(errors) > 0 {
		return ApplyVacancyRequestMultiError(errors)
	}

	return nil
}

func (m *ApplyVacancyRequest) _validateUuid(uuid string) error {
	if matched := _application_service_uuidPattern.MatchString(uuid); !matched {
		return errors.New("invalid uuid format")
	}

	return nil
}

type ApplyVacancyRequestMultiError []error

func (m ApplyVacancyRequestMultiError) Error() string {
	msgs := make([]string, 0, len(m))
	for _, err := range m {
		msgs = append(msgs, err.Error())
	}
	return strings.Join(msgs, "; ")
}

func (m ApplyVacancyRequestMultiError) AllErrors() []error { return m }

type ApplyVacancyRequestValidationError struct {
	field  string
	reason string
	cause  error
	key    bool
}

func (e ApplyVacancyRequestValidationError) Field() string { return e.field }

func (e ApplyVacancyRequestValidationError) Reason() string { return e.reason }

func (e ApplyVacancyRequestValidationError) Cause() error { return e.cause }

func (e ApplyVacancyRequestValidationError) Key() bool { return e.key }

func (e ApplyVacancyRequestValidationError) ErrorName() string {
	return "ApplyVacancyRequestValidationError"
}

func (e ApplyVacancyRequestValidationError) Error() string {
	cause := ""
	if e.cause != nil {
		cause = fmt.Sprintf(" | caused by: %v", e.cause)
	}

	key := ""
	if e.key {
		key = "key for "
	}

	return fmt.Sprintf(
		"invalid %sApplyVacancyRequest.%s: %s%s",
		key,
		e.field,
		e.reason,
		cause)
}

var _ error = ApplyVacancyRequestValidationError{}

var _ interface {
	Field() string
	Reason() string
	Key() bool
	Cause() error
	ErrorName() string
} = ApplyVacancyRequestValidationError{}

func (m *ApplyVacancyResponse) Validate() error {
	return m.validate(false)
}

func (m *ApplyVacancyResponse) ValidateAll() error {
	return m.validate(true)
}

func (m *ApplyVacancyResponse) validate(all bool) error {
	if m == nil {
		return nil
	}

	var errors []error

	if len(errors) > 0 {
		return ApplyVacancyResponseMultiError(errors)
	}

	return nil
}

type ApplyVacancyResponseMultiError []error

func (m ApplyVacancyResponseMultiError) Error() string {
	msgs := make([]string, 0, len(m))
	for _, err := range m {
		msgs = append(msgs, err.Error())
	}
	return strings.Join(msgs, "; ")
}

func (m ApplyVacancyResponseMultiError) AllErrors() []error { return m }

type ApplyVacancyResponseValidationError struct {
	field  string
	reason string
	cause  error
	key    bool
}

func (e ApplyVacancyResponseValidationError) Field() string { return e.field }

func (e ApplyVacancyResponseValidationError) Reason() string { return e.reason }

func (e ApplyVacancyResponseValidationError) Cause() error { return e.cause }

func (e ApplyVacancyResponseValidationError) Key() bool { return e.key }

func (e ApplyVacancyResponseValidationError) ErrorName() string {
	return "ApplyVacancyResponseValidationError"
}

func (e ApplyVacancyResponseValidationError) Error() string {
	cause := ""
	if e.cause != nil {
		cause = fmt.Sprintf(" | caused by: %v", e.cause)
	}

	key := ""
	if e.key {
		key = "key for "
	}

	return fmt.Sprintf(
		"invalid %sApplyVacancyResponse.%s: %s%s",
		key,
		e.field,
		e.reason,
		cause)
}

var _ error = ApplyVacancyResponseValidationError{}

var _ interface {
	Field() string
	Reason() string
	Key() bool
	Cause() error
	ErrorName() string
} = ApplyVacancyResponseValidationError{}

func (m *ChangeStageRequest) Validate() error {
	return m.validate(false)
}

func (m *ChangeStageRequest) ValidateAll() error {
	return m.validate(true)
}

func (m *ChangeStageRequest) validate(all bool) error {
	if m == nil {
		return nil
	}

	var errors []error

	if err := m._validateUuid(m.GetApplicationId()); err != nil {
		err = ChangeStageRequestValidationError{
			field:  "ApplicationId",
			reason: "value must be a valid UUID",
			cause:  err,
		}
		if !all {
			return err
		}
		errors = append(errors, err)
	}

	if m.GetExpectedVersion() <= 0 {
		err := ChangeStageRequestValidationError{
			field:  "ExpectedVersion",
			reason: "value must be greater than 0",
		}
		if !all {
			return err
		}
		errors = append(errors, err)
	}

	if _, ok := _ChangeStageRequest_Stage_NotInLookup[m.GetStage()]; ok {
		err := ChangeStageRequestValidationError{
			field:  "Stage",
			reason: "value must not be in list [PIPELINE_STAGE_UNSPECIFIED]",
		}
		if !all {
			return err
		}
		errors = append(errors, err)
	}

	if _, ok := PipelineStage_name[int32(m.GetStage())]; !ok {
		err := ChangeStageRequestValidationError{
			field:  "Stage",
			reason: "value must be one of the defined enum values",
		}
		if !all {
			return err
		}
		errors = append(errors, err)
	}

	if len(errors) > 0 {
		return ChangeStageRequestMultiError(errors)
	}

	return nil
}

func (m *ChangeStageRequest) _validateUuid(uuid string) error {
	if matched := _application_service_uuidPattern.MatchString(uuid); !matched {
		return errors.New("invalid uuid format")
	}

	return nil
}

type ChangeStageRequestMultiError []error

func (m ChangeStageRequestMultiError) Error() string {
	msgs := make([]string, 0, len(m))
	for _, err := range m {
		msgs = append(msgs, err.Error())
	}
	return strings.Join(msgs, "; ")
}

func (m ChangeStageRequestMultiError) AllErrors() []error { return m }

type ChangeStageRequestValidationError struct {
	field  string
	reason string
	cause  error
	key    bool
}

func (e ChangeStageRequestValidationError) Field() string { return e.field }

func (e ChangeStageRequestValidationError) Reason() string { return e.reason }

func (e ChangeStageRequestValidationError) Cause() error { return e.cause }

func (e ChangeStageRequestValidationError) Key() bool { return e.key }

func (e ChangeStageRequestValidationError) ErrorName() string {
	return "ChangeStageRequestValidationError"
}

func (e ChangeStageRequestValidationError) Error() string {
	cause := ""
	if e.cause != nil {
		cause = fmt.Sprintf(" | caused by: %v", e.cause)
	}

	key := ""
	if e.key {
		key = "key for "
	}

	return fmt.Sprintf(
		"invalid %sChangeStageRequest.%s: %s%s",
		key,
		e.field,
		e.reason,
		cause)
}

var _ error = ChangeStageRequestValidationError{}

var _ interface {
	Field() string
	Reason() string
	Key() bool
	Cause() error
	ErrorName() string
} = ChangeStageRequestValidationError{}

var _ChangeStageRequest_Stage_NotInLookup = map[PipelineStage]struct{}{
	0: {},
}

func (m *ChangeStageResponse) Validate() error {
	return m.validate(false)
}

func (m *ChangeStageResponse) ValidateAll() error {
	return m.validate(true)
}

func (m *ChangeStageResponse) validate(all bool) error {
	if m == nil {
		return nil
	}

	var errors []error

	if len(errors) > 0 {
		return ChangeStageResponseMultiError(errors)
	}

	return nil
}

type ChangeStageResponseMultiError []error

func (m ChangeStageResponseMultiError) Error() string {
	msgs := make([]string, 0, len(m))
	for _, err := range m {
		msgs = append(msgs, err.Error())
	}
	return strings.Join(msgs, "; ")
}

func (m ChangeStageResponseMultiError) AllErrors() []error { return m }

type ChangeStageResponseValidationError struct {
	field  string
	reason string
	cause  error
	key    bool
}

func (e ChangeStageResponseValidationError) Field() string { return e.field }

func (e ChangeStageResponseValidationError) Reason() string { return e.reason }

func (e ChangeStageResponseValidationError) Cause() error { return e.cause }

func (e ChangeStageResponseValidationError) Key() bool { return e.key }

func (e ChangeStageResponseValidationError) ErrorName() string {
	return "ChangeStageResponseValidationError"
}

func (e ChangeStageResponseValidationError) Error() string {
	cause := ""
	if e.cause != nil {
		cause = fmt.Sprintf(" | caused by: %v", e.cause)
	}

	key := ""
	if e.key {
		key = "key for "
	}

	return fmt.Sprintf(
		"invalid %sChangeStageResponse.%s: %s%s",
		key,
		e.field,
		e.reason,
		cause)
}

var _ error = ChangeStageResponseValidationError{}

var _ interface {
	Field() string
	Reason() string
	Key() bool
	Cause() error
	ErrorName() string
} = ChangeStageResponseValidationError{}

func (m *RejectApplicationRequest) Validate() error {
	return m.validate(false)
}

func (m *RejectApplicationRequest) ValidateAll() error {
	return m.validate(true)
}

func (m *RejectApplicationRequest) validate(all bool) error {
	if m == nil {
		return nil
	}

	var errors []error

	if err := m._validateUuid(m.GetApplicationId()); err != nil {
		err = RejectApplicationRequestValidationError{
			field:  "ApplicationId",
			reason: "value must be a valid UUID",
			cause:  err,
		}
		if !all {
			return err
		}
		errors = append(errors, err)
	}

	if m.GetExpectedVersion() <= 0 {
		err := RejectApplicationRequestValidationError{
			field:  "ExpectedVersion",
			reason: "value must be greater than 0",
		}
		if !all {
			return err
		}
		errors = append(errors, err)
	}

	if _, ok := _RejectApplicationRequest_Code_NotInLookup[m.GetCode()]; ok {
		err := RejectApplicationRequestValidationError{
			field:  "Code",
			reason: "value must not be in list [REJECT_CODE_UNSPECIFIED]",
		}
		if !all {
			return err
		}
		errors = append(errors, err)
	}

	if _, ok := RejectCode_name[int32(m.GetCode())]; !ok {
		err := RejectApplicationRequestValidationError{
			field:  "Code",
			reason: "value must be one of the defined enum values",
		}
		if !all {
			return err
		}
		errors = append(errors, err)
	}

	if len(errors) > 0 {
		return RejectApplicationRequestMultiError(errors)
	}

	return nil
}

func (m *RejectApplicationRequest) _validateUuid(uuid string) error {
	if matched := _application_service_uuidPattern.MatchString(uuid); !matched {
		return errors.New("invalid uuid format")
	}

	return nil
}

type RejectApplicationRequestMultiError []error

func (m RejectApplicationRequestMultiError) Error() string {
	msgs := make([]string, 0, len(m))
	for _, err := range m {
		msgs = append(msgs, err.Error())
	}
	return strings.Join(msgs, "; ")
}

func (m RejectApplicationRequestMultiError) AllErrors() []error { return m }

type RejectApplicationRequestValidationError struct {
	field  string
	reason string
	cause  error
	key    bool
}

func (e RejectApplicationRequestValidationError) Field() string { return e.field }

func (e RejectApplicationRequestValidationError) Reason() string { return e.reason }

func (e RejectApplicationRequestValidationError) Cause() error { return e.cause }

func (e RejectApplicationRequestValidationError) Key() bool { return e.key }

func (e RejectApplicationRequestValidationError) ErrorName() string {
	return "RejectApplicationRequestValidationError"
}

func (e RejectApplicationRequestValidationError) Error() string {
	cause := ""
	if e.cause != nil {
		cause = fmt.Sprintf(" | caused by: %v", e.cause)
	}

	key := ""
	if e.key {
		key = "key for "
	}

	return fmt.Sprintf(
		"invalid %sRejectApplicationRequest.%s: %s%s",
		key,
		e.field,
		e.reason,
		cause)
}

var _ error = RejectApplicationRequestValidationError{}

var _ interface {
	Field() string
	Reason() string
	Key() bool
	Cause() error
	ErrorName() string
} = RejectApplicationRequestValidationError{}

var _RejectApplicationRequest_Code_NotInLookup = map[RejectCode]struct{}{
	0: {},
}

func (m *RejectApplicationResponse) Validate() error {
	return m.validate(false)
}

func (m *RejectApplicationResponse) ValidateAll() error {
	return m.validate(true)
}

func (m *RejectApplicationResponse) validate(all bool) error {
	if m == nil {
		return nil
	}

	var errors []error

	if len(errors) > 0 {
		return RejectApplicationResponseMultiError(errors)
	}

	return nil
}

type RejectApplicationResponseMultiError []error

func (m RejectApplicationResponseMultiError) Error() string {
	msgs := make([]string, 0, len(m))
	for _, err := range m {
		msgs = append(msgs, err.Error())
	}
	return strings.Join(msgs, "; ")
}

func (m RejectApplicationResponseMultiError) AllErrors() []error { return m }

type RejectApplicationResponseValidationError struct {
	field  string
	reason string
	cause  error
	key    bool
}

func (e RejectApplicationResponseValidationError) Field() string { return e.field }

func (e RejectApplicationResponseValidationError) Reason() string { return e.reason }

func (e RejectApplicationResponseValidationError) Cause() error { return e.cause }

func (e RejectApplicationResponseValidationError) Key() bool { return e.key }

func (e RejectApplicationResponseValidationError) ErrorName() string {
	return "RejectApplicationResponseValidationError"
}

func (e RejectApplicationResponseValidationError) Error() string {
	cause := ""
	if e.cause != nil {
		cause = fmt.Sprintf(" | caused by: %v", e.cause)
	}

	key := ""
	if e.key {
		key = "key for "
	}

	return fmt.Sprintf(
		"invalid %sRejectApplicationResponse.%s: %s%s",
		key,
		e.field,
		e.reason,
		cause)
}

var _ error = RejectApplicationResponseValidationError{}

var _ interface {
	Field() string
	Reason() string
	Key() bool
	Cause() error
	ErrorName() string
} = RejectApplicationResponseValidationError{}

func (m *WithdrawApplicationRequest) Validate() error {
	return m.validate(false)
}

func (m *WithdrawApplicationRequest) ValidateAll() error {
	return m.validate(true)
}

func (m *WithdrawApplicationRequest) validate(all bool) error {
	if m == nil {
		return nil
	}

	var errors []error

	if err := m._validateUuid(m.GetApplicationId()); err != nil {
		err = WithdrawApplicationRequestValidationError{
			field:  "ApplicationId",
			reason: "value must be a valid UUID",
			cause:  err,
		}
		if !all {
			return err
		}
		errors = append(errors, err)
	}

	if m.GetExpectedVersion() <= 0 {
		err := WithdrawApplicationRequestValidationError{
			field:  "ExpectedVersion",
			reason: "value must be greater than 0",
		}
		if !all {
			return err
		}
		errors = append(errors, err)
	}

	if len(errors) > 0 {
		return WithdrawApplicationRequestMultiError(errors)
	}

	return nil
}

func (m *WithdrawApplicationRequest) _validateUuid(uuid string) error {
	if matched := _application_service_uuidPattern.MatchString(uuid); !matched {
		return errors.New("invalid uuid format")
	}

	return nil
}

type WithdrawApplicationRequestMultiError []error

func (m WithdrawApplicationRequestMultiError) Error() string {
	msgs := make([]string, 0, len(m))
	for _, err := range m {
		msgs = append(msgs, err.Error())
	}
	return strings.Join(msgs, "; ")
}

func (m WithdrawApplicationRequestMultiError) AllErrors() []error { return m }

type WithdrawApplicationRequestValidationError struct {
	field  string
	reason string
	cause  error
	key    bool
}

func (e WithdrawApplicationRequestValidationError) Field() string { return e.field }

func (e WithdrawApplicationRequestValidationError) Reason() string { return e.reason }

func (e WithdrawApplicationRequestValidationError) Cause() error { return e.cause }

func (e WithdrawApplicationRequestValidationError) Key() bool { return e.key }

func (e WithdrawApplicationRequestValidationError) ErrorName() string {
	return "WithdrawApplicationRequestValidationError"
}

func (e WithdrawApplicationRequestValidationError) Error() string {
	cause := ""
	if e.cause != nil {
		cause = fmt.Sprintf(" | caused by: %v", e.cause)
	}

	key := ""
	if e.key {
		key = "key for "
	}

	return fmt.Sprintf(
		"invalid %sWithdrawApplicationRequest.%s: %s%s",
		key,
		e.field,
		e.reason,
		cause)
}

var _ error = WithdrawApplicationRequestValidationError{}

var _ interface {
	Field() string
	Reason() string
	Key() bool
	Cause() error
	ErrorName() string
} = WithdrawApplicationRequestValidationError{}

func (m *WithdrawApplicationResponse) Validate() error {
	return m.validate(false)
}

func (m *WithdrawApplicationResponse) ValidateAll() error {
	return m.validate(true)
}

func (m *WithdrawApplicationResponse) validate(all bool) error {
	if m == nil {
		return nil
	}

	var errors []error

	if len(errors) > 0 {
		return WithdrawApplicationResponseMultiError(errors)
	}

	return nil
}

type WithdrawApplicationResponseMultiError []error

func (m WithdrawApplicationResponseMultiError) Error() string {
	msgs := make([]string, 0, len(m))
	for _, err := range m {
		msgs = append(msgs, err.Error())
	}
	return strings.Join(msgs, "; ")
}

func (m WithdrawApplicationResponseMultiError) AllErrors() []error { return m }

type WithdrawApplicationResponseValidationError struct {
	field  string
	reason string
	cause  error
	key    bool
}

func (e WithdrawApplicationResponseValidationError) Field() string { return e.field }

func (e WithdrawApplicationResponseValidationError) Reason() string { return e.reason }

func (e WithdrawApplicationResponseValidationError) Cause() error { return e.cause }

func (e WithdrawApplicationResponseValidationError) Key() bool { return e.key }

func (e WithdrawApplicationResponseValidationError) ErrorName() string {
	return "WithdrawApplicationResponseValidationError"
}

func (e WithdrawApplicationResponseValidationError) Error() string {
	cause := ""
	if e.cause != nil {
		cause = fmt.Sprintf(" | caused by: %v", e.cause)
	}

	key := ""
	if e.key {
		key = "key for "
	}

	return fmt.Sprintf(
		"invalid %sWithdrawApplicationResponse.%s: %s%s",
		key,
		e.field,
		e.reason,
		cause)
}

var _ error = WithdrawApplicationResponseValidationError{}

var _ interface {
	Field() string
	Reason() string
	Key() bool
	Cause() error
	ErrorName() string
} = WithdrawApplicationResponseValidationError{}

func (m *GetApplicationRequest) Validate() error {
	return m.validate(false)
}

func (m *GetApplicationRequest) ValidateAll() error {
	return m.validate(true)
}

func (m *GetApplicationRequest) validate(all bool) error {
	if m == nil {
		return nil
	}

	var errors []error

	if err := m._validateUuid(m.GetApplicationId()); err != nil {
		err = GetApplicationRequestValidationError{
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
		return GetApplicationRequestMultiError(errors)
	}

	return nil
}

func (m *GetApplicationRequest) _validateUuid(uuid string) error {
	if matched := _application_service_uuidPattern.MatchString(uuid); !matched {
		return errors.New("invalid uuid format")
	}

	return nil
}

type GetApplicationRequestMultiError []error

func (m GetApplicationRequestMultiError) Error() string {
	msgs := make([]string, 0, len(m))
	for _, err := range m {
		msgs = append(msgs, err.Error())
	}
	return strings.Join(msgs, "; ")
}

func (m GetApplicationRequestMultiError) AllErrors() []error { return m }

type GetApplicationRequestValidationError struct {
	field  string
	reason string
	cause  error
	key    bool
}

func (e GetApplicationRequestValidationError) Field() string { return e.field }

func (e GetApplicationRequestValidationError) Reason() string { return e.reason }

func (e GetApplicationRequestValidationError) Cause() error { return e.cause }

func (e GetApplicationRequestValidationError) Key() bool { return e.key }

func (e GetApplicationRequestValidationError) ErrorName() string {
	return "GetApplicationRequestValidationError"
}

func (e GetApplicationRequestValidationError) Error() string {
	cause := ""
	if e.cause != nil {
		cause = fmt.Sprintf(" | caused by: %v", e.cause)
	}

	key := ""
	if e.key {
		key = "key for "
	}

	return fmt.Sprintf(
		"invalid %sGetApplicationRequest.%s: %s%s",
		key,
		e.field,
		e.reason,
		cause)
}

var _ error = GetApplicationRequestValidationError{}

var _ interface {
	Field() string
	Reason() string
	Key() bool
	Cause() error
	ErrorName() string
} = GetApplicationRequestValidationError{}

func (m *GetApplicationResponse) Validate() error {
	return m.validate(false)
}

func (m *GetApplicationResponse) ValidateAll() error {
	return m.validate(true)
}

func (m *GetApplicationResponse) validate(all bool) error {
	if m == nil {
		return nil
	}

	var errors []error

	if all {
		switch v := interface{}(m.GetApplication()).(type) {
		case interface{ ValidateAll() error }:
			if err := v.ValidateAll(); err != nil {
				errors = append(errors, GetApplicationResponseValidationError{
					field:  "Application",
					reason: "embedded message failed validation",
					cause:  err,
				})
			}
		case interface{ Validate() error }:
			if err := v.Validate(); err != nil {
				errors = append(errors, GetApplicationResponseValidationError{
					field:  "Application",
					reason: "embedded message failed validation",
					cause:  err,
				})
			}
		}
	} else if v, ok := interface{}(m.GetApplication()).(interface{ Validate() error }); ok {
		if err := v.Validate(); err != nil {
			return GetApplicationResponseValidationError{
				field:  "Application",
				reason: "embedded message failed validation",
				cause:  err,
			}
		}
	}

	if len(errors) > 0 {
		return GetApplicationResponseMultiError(errors)
	}

	return nil
}

type GetApplicationResponseMultiError []error

func (m GetApplicationResponseMultiError) Error() string {
	msgs := make([]string, 0, len(m))
	for _, err := range m {
		msgs = append(msgs, err.Error())
	}
	return strings.Join(msgs, "; ")
}

func (m GetApplicationResponseMultiError) AllErrors() []error { return m }

type GetApplicationResponseValidationError struct {
	field  string
	reason string
	cause  error
	key    bool
}

func (e GetApplicationResponseValidationError) Field() string { return e.field }

func (e GetApplicationResponseValidationError) Reason() string { return e.reason }

func (e GetApplicationResponseValidationError) Cause() error { return e.cause }

func (e GetApplicationResponseValidationError) Key() bool { return e.key }

func (e GetApplicationResponseValidationError) ErrorName() string {
	return "GetApplicationResponseValidationError"
}

func (e GetApplicationResponseValidationError) Error() string {
	cause := ""
	if e.cause != nil {
		cause = fmt.Sprintf(" | caused by: %v", e.cause)
	}

	key := ""
	if e.key {
		key = "key for "
	}

	return fmt.Sprintf(
		"invalid %sGetApplicationResponse.%s: %s%s",
		key,
		e.field,
		e.reason,
		cause)
}

var _ error = GetApplicationResponseValidationError{}

var _ interface {
	Field() string
	Reason() string
	Key() bool
	Cause() error
	ErrorName() string
} = GetApplicationResponseValidationError{}

func (m *GetPipelineHistoryRequest) Validate() error {
	return m.validate(false)
}

func (m *GetPipelineHistoryRequest) ValidateAll() error {
	return m.validate(true)
}

func (m *GetPipelineHistoryRequest) validate(all bool) error {
	if m == nil {
		return nil
	}

	var errors []error

	if err := m._validateUuid(m.GetApplicationId()); err != nil {
		err = GetPipelineHistoryRequestValidationError{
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
		return GetPipelineHistoryRequestMultiError(errors)
	}

	return nil
}

func (m *GetPipelineHistoryRequest) _validateUuid(uuid string) error {
	if matched := _application_service_uuidPattern.MatchString(uuid); !matched {
		return errors.New("invalid uuid format")
	}

	return nil
}

type GetPipelineHistoryRequestMultiError []error

func (m GetPipelineHistoryRequestMultiError) Error() string {
	msgs := make([]string, 0, len(m))
	for _, err := range m {
		msgs = append(msgs, err.Error())
	}
	return strings.Join(msgs, "; ")
}

func (m GetPipelineHistoryRequestMultiError) AllErrors() []error { return m }

type GetPipelineHistoryRequestValidationError struct {
	field  string
	reason string
	cause  error
	key    bool
}

func (e GetPipelineHistoryRequestValidationError) Field() string { return e.field }

func (e GetPipelineHistoryRequestValidationError) Reason() string { return e.reason }

func (e GetPipelineHistoryRequestValidationError) Cause() error { return e.cause }

func (e GetPipelineHistoryRequestValidationError) Key() bool { return e.key }

func (e GetPipelineHistoryRequestValidationError) ErrorName() string {
	return "GetPipelineHistoryRequestValidationError"
}

func (e GetPipelineHistoryRequestValidationError) Error() string {
	cause := ""
	if e.cause != nil {
		cause = fmt.Sprintf(" | caused by: %v", e.cause)
	}

	key := ""
	if e.key {
		key = "key for "
	}

	return fmt.Sprintf(
		"invalid %sGetPipelineHistoryRequest.%s: %s%s",
		key,
		e.field,
		e.reason,
		cause)
}

var _ error = GetPipelineHistoryRequestValidationError{}

var _ interface {
	Field() string
	Reason() string
	Key() bool
	Cause() error
	ErrorName() string
} = GetPipelineHistoryRequestValidationError{}

func (m *GetPipelineHistoryResponse) Validate() error {
	return m.validate(false)
}

func (m *GetPipelineHistoryResponse) ValidateAll() error {
	return m.validate(true)
}

func (m *GetPipelineHistoryResponse) validate(all bool) error {
	if m == nil {
		return nil
	}

	var errors []error

	if all {
		switch v := interface{}(m.GetApplication()).(type) {
		case interface{ ValidateAll() error }:
			if err := v.ValidateAll(); err != nil {
				errors = append(errors, GetPipelineHistoryResponseValidationError{
					field:  "Application",
					reason: "embedded message failed validation",
					cause:  err,
				})
			}
		case interface{ Validate() error }:
			if err := v.Validate(); err != nil {
				errors = append(errors, GetPipelineHistoryResponseValidationError{
					field:  "Application",
					reason: "embedded message failed validation",
					cause:  err,
				})
			}
		}
	} else if v, ok := interface{}(m.GetApplication()).(interface{ Validate() error }); ok {
		if err := v.Validate(); err != nil {
			return GetPipelineHistoryResponseValidationError{
				field:  "Application",
				reason: "embedded message failed validation",
				cause:  err,
			}
		}
	}

	for idx, item := range m.GetTransitions() {
		_, _ = idx, item

		if all {
			switch v := interface{}(item).(type) {
			case interface{ ValidateAll() error }:
				if err := v.ValidateAll(); err != nil {
					errors = append(errors, GetPipelineHistoryResponseValidationError{
						field:  fmt.Sprintf("Transitions[%v]", idx),
						reason: "embedded message failed validation",
						cause:  err,
					})
				}
			case interface{ Validate() error }:
				if err := v.Validate(); err != nil {
					errors = append(errors, GetPipelineHistoryResponseValidationError{
						field:  fmt.Sprintf("Transitions[%v]", idx),
						reason: "embedded message failed validation",
						cause:  err,
					})
				}
			}
		} else if v, ok := interface{}(item).(interface{ Validate() error }); ok {
			if err := v.Validate(); err != nil {
				return GetPipelineHistoryResponseValidationError{
					field:  fmt.Sprintf("Transitions[%v]", idx),
					reason: "embedded message failed validation",
					cause:  err,
				}
			}
		}

	}

	if len(errors) > 0 {
		return GetPipelineHistoryResponseMultiError(errors)
	}

	return nil
}

type GetPipelineHistoryResponseMultiError []error

func (m GetPipelineHistoryResponseMultiError) Error() string {
	msgs := make([]string, 0, len(m))
	for _, err := range m {
		msgs = append(msgs, err.Error())
	}
	return strings.Join(msgs, "; ")
}

func (m GetPipelineHistoryResponseMultiError) AllErrors() []error { return m }

type GetPipelineHistoryResponseValidationError struct {
	field  string
	reason string
	cause  error
	key    bool
}

func (e GetPipelineHistoryResponseValidationError) Field() string { return e.field }

func (e GetPipelineHistoryResponseValidationError) Reason() string { return e.reason }

func (e GetPipelineHistoryResponseValidationError) Cause() error { return e.cause }

func (e GetPipelineHistoryResponseValidationError) Key() bool { return e.key }

func (e GetPipelineHistoryResponseValidationError) ErrorName() string {
	return "GetPipelineHistoryResponseValidationError"
}

func (e GetPipelineHistoryResponseValidationError) Error() string {
	cause := ""
	if e.cause != nil {
		cause = fmt.Sprintf(" | caused by: %v", e.cause)
	}

	key := ""
	if e.key {
		key = "key for "
	}

	return fmt.Sprintf(
		"invalid %sGetPipelineHistoryResponse.%s: %s%s",
		key,
		e.field,
		e.reason,
		cause)
}

var _ error = GetPipelineHistoryResponseValidationError{}

var _ interface {
	Field() string
	Reason() string
	Key() bool
	Cause() error
	ErrorName() string
} = GetPipelineHistoryResponseValidationError{}
