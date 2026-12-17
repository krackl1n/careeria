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

var _interview_service_uuidPattern = regexp.MustCompile("^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$")

func (m *InterviewParticipantInput) Validate() error {
	return m.validate(false)
}

func (m *InterviewParticipantInput) ValidateAll() error {
	return m.validate(true)
}

func (m *InterviewParticipantInput) validate(all bool) error {
	if m == nil {
		return nil
	}

	var errors []error

	if err := m._validateUuid(m.GetIdentityId()); err != nil {
		err = InterviewParticipantInputValidationError{
			field:  "IdentityId",
			reason: "value must be a valid UUID",
			cause:  err,
		}
		if !all {
			return err
		}
		errors = append(errors, err)
	}

	if _, ok := _InterviewParticipantInput_Role_NotInLookup[m.GetRole()]; ok {
		err := InterviewParticipantInputValidationError{
			field:  "Role",
			reason: "value must not be in list [PARTICIPANT_ROLE_UNSPECIFIED]",
		}
		if !all {
			return err
		}
		errors = append(errors, err)
	}

	if _, ok := ParticipantRole_name[int32(m.GetRole())]; !ok {
		err := InterviewParticipantInputValidationError{
			field:  "Role",
			reason: "value must be one of the defined enum values",
		}
		if !all {
			return err
		}
		errors = append(errors, err)
	}

	if len(errors) > 0 {
		return InterviewParticipantInputMultiError(errors)
	}

	return nil
}

func (m *InterviewParticipantInput) _validateUuid(uuid string) error {
	if matched := _interview_service_uuidPattern.MatchString(uuid); !matched {
		return errors.New("invalid uuid format")
	}

	return nil
}

type InterviewParticipantInputMultiError []error

func (m InterviewParticipantInputMultiError) Error() string {
	msgs := make([]string, 0, len(m))
	for _, err := range m {
		msgs = append(msgs, err.Error())
	}
	return strings.Join(msgs, "; ")
}

func (m InterviewParticipantInputMultiError) AllErrors() []error { return m }

type InterviewParticipantInputValidationError struct {
	field  string
	reason string
	cause  error
	key    bool
}

func (e InterviewParticipantInputValidationError) Field() string { return e.field }

func (e InterviewParticipantInputValidationError) Reason() string { return e.reason }

func (e InterviewParticipantInputValidationError) Cause() error { return e.cause }

func (e InterviewParticipantInputValidationError) Key() bool { return e.key }

func (e InterviewParticipantInputValidationError) ErrorName() string {
	return "InterviewParticipantInputValidationError"
}

func (e InterviewParticipantInputValidationError) Error() string {
	cause := ""
	if e.cause != nil {
		cause = fmt.Sprintf(" | caused by: %v", e.cause)
	}

	key := ""
	if e.key {
		key = "key for "
	}

	return fmt.Sprintf(
		"invalid %sInterviewParticipantInput.%s: %s%s",
		key,
		e.field,
		e.reason,
		cause)
}

var _ error = InterviewParticipantInputValidationError{}

var _ interface {
	Field() string
	Reason() string
	Key() bool
	Cause() error
	ErrorName() string
} = InterviewParticipantInputValidationError{}

var _InterviewParticipantInput_Role_NotInLookup = map[ParticipantRole]struct{}{
	0: {},
}

func (m *ScheduleInterviewRequest) Validate() error {
	return m.validate(false)
}

func (m *ScheduleInterviewRequest) ValidateAll() error {
	return m.validate(true)
}

func (m *ScheduleInterviewRequest) validate(all bool) error {
	if m == nil {
		return nil
	}

	var errors []error

	if err := m._validateUuid(m.GetApplicationId()); err != nil {
		err = ScheduleInterviewRequestValidationError{
			field:  "ApplicationId",
			reason: "value must be a valid UUID",
			cause:  err,
		}
		if !all {
			return err
		}
		errors = append(errors, err)
	}

	if _, ok := _ScheduleInterviewRequest_InterviewType_NotInLookup[m.GetInterviewType()]; ok {
		err := ScheduleInterviewRequestValidationError{
			field:  "InterviewType",
			reason: "value must not be in list [INTERVIEW_TYPE_UNSPECIFIED]",
		}
		if !all {
			return err
		}
		errors = append(errors, err)
	}

	if _, ok := InterviewType_name[int32(m.GetInterviewType())]; !ok {
		err := ScheduleInterviewRequestValidationError{
			field:  "InterviewType",
			reason: "value must be one of the defined enum values",
		}
		if !all {
			return err
		}
		errors = append(errors, err)
	}

	if _, ok := _ScheduleInterviewRequest_Format_NotInLookup[m.GetFormat()]; ok {
		err := ScheduleInterviewRequestValidationError{
			field:  "Format",
			reason: "value must not be in list [MEETING_FORMAT_UNSPECIFIED]",
		}
		if !all {
			return err
		}
		errors = append(errors, err)
	}

	if _, ok := MeetingFormat_name[int32(m.GetFormat())]; !ok {
		err := ScheduleInterviewRequestValidationError{
			field:  "Format",
			reason: "value must be one of the defined enum values",
		}
		if !all {
			return err
		}
		errors = append(errors, err)
	}

	if m.GetScheduledStartAt() == nil {
		err := ScheduleInterviewRequestValidationError{
			field:  "ScheduledStartAt",
			reason: "value is required",
		}
		if !all {
			return err
		}
		errors = append(errors, err)
	}

	if m.GetScheduledEndAt() == nil {
		err := ScheduleInterviewRequestValidationError{
			field:  "ScheduledEndAt",
			reason: "value is required",
		}
		if !all {
			return err
		}
		errors = append(errors, err)
	}

	if len(m.GetParticipants()) < 1 {
		err := ScheduleInterviewRequestValidationError{
			field:  "Participants",
			reason: "value must contain at least 1 item(s)",
		}
		if !all {
			return err
		}
		errors = append(errors, err)
	}

	for idx, item := range m.GetParticipants() {
		_, _ = idx, item

		if all {
			switch v := interface{}(item).(type) {
			case interface{ ValidateAll() error }:
				if err := v.ValidateAll(); err != nil {
					errors = append(errors, ScheduleInterviewRequestValidationError{
						field:  fmt.Sprintf("Participants[%v]", idx),
						reason: "embedded message failed validation",
						cause:  err,
					})
				}
			case interface{ Validate() error }:
				if err := v.Validate(); err != nil {
					errors = append(errors, ScheduleInterviewRequestValidationError{
						field:  fmt.Sprintf("Participants[%v]", idx),
						reason: "embedded message failed validation",
						cause:  err,
					})
				}
			}
		} else if v, ok := interface{}(item).(interface{ Validate() error }); ok {
			if err := v.Validate(); err != nil {
				return ScheduleInterviewRequestValidationError{
					field:  fmt.Sprintf("Participants[%v]", idx),
					reason: "embedded message failed validation",
					cause:  err,
				}
			}
		}

	}

	if len(errors) > 0 {
		return ScheduleInterviewRequestMultiError(errors)
	}

	return nil
}

func (m *ScheduleInterviewRequest) _validateUuid(uuid string) error {
	if matched := _interview_service_uuidPattern.MatchString(uuid); !matched {
		return errors.New("invalid uuid format")
	}

	return nil
}

type ScheduleInterviewRequestMultiError []error

func (m ScheduleInterviewRequestMultiError) Error() string {
	msgs := make([]string, 0, len(m))
	for _, err := range m {
		msgs = append(msgs, err.Error())
	}
	return strings.Join(msgs, "; ")
}

func (m ScheduleInterviewRequestMultiError) AllErrors() []error { return m }

type ScheduleInterviewRequestValidationError struct {
	field  string
	reason string
	cause  error
	key    bool
}

func (e ScheduleInterviewRequestValidationError) Field() string { return e.field }

func (e ScheduleInterviewRequestValidationError) Reason() string { return e.reason }

func (e ScheduleInterviewRequestValidationError) Cause() error { return e.cause }

func (e ScheduleInterviewRequestValidationError) Key() bool { return e.key }

func (e ScheduleInterviewRequestValidationError) ErrorName() string {
	return "ScheduleInterviewRequestValidationError"
}

func (e ScheduleInterviewRequestValidationError) Error() string {
	cause := ""
	if e.cause != nil {
		cause = fmt.Sprintf(" | caused by: %v", e.cause)
	}

	key := ""
	if e.key {
		key = "key for "
	}

	return fmt.Sprintf(
		"invalid %sScheduleInterviewRequest.%s: %s%s",
		key,
		e.field,
		e.reason,
		cause)
}

var _ error = ScheduleInterviewRequestValidationError{}

var _ interface {
	Field() string
	Reason() string
	Key() bool
	Cause() error
	ErrorName() string
} = ScheduleInterviewRequestValidationError{}

var _ScheduleInterviewRequest_InterviewType_NotInLookup = map[InterviewType]struct{}{
	0: {},
}

var _ScheduleInterviewRequest_Format_NotInLookup = map[MeetingFormat]struct{}{
	0: {},
}

func (m *ScheduleInterviewResponse) Validate() error {
	return m.validate(false)
}

func (m *ScheduleInterviewResponse) ValidateAll() error {
	return m.validate(true)
}

func (m *ScheduleInterviewResponse) validate(all bool) error {
	if m == nil {
		return nil
	}

	var errors []error

	if len(errors) > 0 {
		return ScheduleInterviewResponseMultiError(errors)
	}

	return nil
}

type ScheduleInterviewResponseMultiError []error

func (m ScheduleInterviewResponseMultiError) Error() string {
	msgs := make([]string, 0, len(m))
	for _, err := range m {
		msgs = append(msgs, err.Error())
	}
	return strings.Join(msgs, "; ")
}

func (m ScheduleInterviewResponseMultiError) AllErrors() []error { return m }

type ScheduleInterviewResponseValidationError struct {
	field  string
	reason string
	cause  error
	key    bool
}

func (e ScheduleInterviewResponseValidationError) Field() string { return e.field }

func (e ScheduleInterviewResponseValidationError) Reason() string { return e.reason }

func (e ScheduleInterviewResponseValidationError) Cause() error { return e.cause }

func (e ScheduleInterviewResponseValidationError) Key() bool { return e.key }

func (e ScheduleInterviewResponseValidationError) ErrorName() string {
	return "ScheduleInterviewResponseValidationError"
}

func (e ScheduleInterviewResponseValidationError) Error() string {
	cause := ""
	if e.cause != nil {
		cause = fmt.Sprintf(" | caused by: %v", e.cause)
	}

	key := ""
	if e.key {
		key = "key for "
	}

	return fmt.Sprintf(
		"invalid %sScheduleInterviewResponse.%s: %s%s",
		key,
		e.field,
		e.reason,
		cause)
}

var _ error = ScheduleInterviewResponseValidationError{}

var _ interface {
	Field() string
	Reason() string
	Key() bool
	Cause() error
	ErrorName() string
} = ScheduleInterviewResponseValidationError{}

func (m *CompleteInterviewRequest) Validate() error {
	return m.validate(false)
}

func (m *CompleteInterviewRequest) ValidateAll() error {
	return m.validate(true)
}

func (m *CompleteInterviewRequest) validate(all bool) error {
	if m == nil {
		return nil
	}

	var errors []error

	if err := m._validateUuid(m.GetInterviewId()); err != nil {
		err = CompleteInterviewRequestValidationError{
			field:  "InterviewId",
			reason: "value must be a valid UUID",
			cause:  err,
		}
		if !all {
			return err
		}
		errors = append(errors, err)
	}

	if m.GetExpectedVersion() <= 0 {
		err := CompleteInterviewRequestValidationError{
			field:  "ExpectedVersion",
			reason: "value must be greater than 0",
		}
		if !all {
			return err
		}
		errors = append(errors, err)
	}

	if len(errors) > 0 {
		return CompleteInterviewRequestMultiError(errors)
	}

	return nil
}

func (m *CompleteInterviewRequest) _validateUuid(uuid string) error {
	if matched := _interview_service_uuidPattern.MatchString(uuid); !matched {
		return errors.New("invalid uuid format")
	}

	return nil
}

type CompleteInterviewRequestMultiError []error

func (m CompleteInterviewRequestMultiError) Error() string {
	msgs := make([]string, 0, len(m))
	for _, err := range m {
		msgs = append(msgs, err.Error())
	}
	return strings.Join(msgs, "; ")
}

func (m CompleteInterviewRequestMultiError) AllErrors() []error { return m }

type CompleteInterviewRequestValidationError struct {
	field  string
	reason string
	cause  error
	key    bool
}

func (e CompleteInterviewRequestValidationError) Field() string { return e.field }

func (e CompleteInterviewRequestValidationError) Reason() string { return e.reason }

func (e CompleteInterviewRequestValidationError) Cause() error { return e.cause }

func (e CompleteInterviewRequestValidationError) Key() bool { return e.key }

func (e CompleteInterviewRequestValidationError) ErrorName() string {
	return "CompleteInterviewRequestValidationError"
}

func (e CompleteInterviewRequestValidationError) Error() string {
	cause := ""
	if e.cause != nil {
		cause = fmt.Sprintf(" | caused by: %v", e.cause)
	}

	key := ""
	if e.key {
		key = "key for "
	}

	return fmt.Sprintf(
		"invalid %sCompleteInterviewRequest.%s: %s%s",
		key,
		e.field,
		e.reason,
		cause)
}

var _ error = CompleteInterviewRequestValidationError{}

var _ interface {
	Field() string
	Reason() string
	Key() bool
	Cause() error
	ErrorName() string
} = CompleteInterviewRequestValidationError{}

func (m *CompleteInterviewResponse) Validate() error {
	return m.validate(false)
}

func (m *CompleteInterviewResponse) ValidateAll() error {
	return m.validate(true)
}

func (m *CompleteInterviewResponse) validate(all bool) error {
	if m == nil {
		return nil
	}

	var errors []error

	if len(errors) > 0 {
		return CompleteInterviewResponseMultiError(errors)
	}

	return nil
}

type CompleteInterviewResponseMultiError []error

func (m CompleteInterviewResponseMultiError) Error() string {
	msgs := make([]string, 0, len(m))
	for _, err := range m {
		msgs = append(msgs, err.Error())
	}
	return strings.Join(msgs, "; ")
}

func (m CompleteInterviewResponseMultiError) AllErrors() []error { return m }

type CompleteInterviewResponseValidationError struct {
	field  string
	reason string
	cause  error
	key    bool
}

func (e CompleteInterviewResponseValidationError) Field() string { return e.field }

func (e CompleteInterviewResponseValidationError) Reason() string { return e.reason }

func (e CompleteInterviewResponseValidationError) Cause() error { return e.cause }

func (e CompleteInterviewResponseValidationError) Key() bool { return e.key }

func (e CompleteInterviewResponseValidationError) ErrorName() string {
	return "CompleteInterviewResponseValidationError"
}

func (e CompleteInterviewResponseValidationError) Error() string {
	cause := ""
	if e.cause != nil {
		cause = fmt.Sprintf(" | caused by: %v", e.cause)
	}

	key := ""
	if e.key {
		key = "key for "
	}

	return fmt.Sprintf(
		"invalid %sCompleteInterviewResponse.%s: %s%s",
		key,
		e.field,
		e.reason,
		cause)
}

var _ error = CompleteInterviewResponseValidationError{}

var _ interface {
	Field() string
	Reason() string
	Key() bool
	Cause() error
	ErrorName() string
} = CompleteInterviewResponseValidationError{}

func (m *CancelInterviewRequest) Validate() error {
	return m.validate(false)
}

func (m *CancelInterviewRequest) ValidateAll() error {
	return m.validate(true)
}

func (m *CancelInterviewRequest) validate(all bool) error {
	if m == nil {
		return nil
	}

	var errors []error

	if err := m._validateUuid(m.GetInterviewId()); err != nil {
		err = CancelInterviewRequestValidationError{
			field:  "InterviewId",
			reason: "value must be a valid UUID",
			cause:  err,
		}
		if !all {
			return err
		}
		errors = append(errors, err)
	}

	if m.GetExpectedVersion() <= 0 {
		err := CancelInterviewRequestValidationError{
			field:  "ExpectedVersion",
			reason: "value must be greater than 0",
		}
		if !all {
			return err
		}
		errors = append(errors, err)
	}

	if len(errors) > 0 {
		return CancelInterviewRequestMultiError(errors)
	}

	return nil
}

func (m *CancelInterviewRequest) _validateUuid(uuid string) error {
	if matched := _interview_service_uuidPattern.MatchString(uuid); !matched {
		return errors.New("invalid uuid format")
	}

	return nil
}

type CancelInterviewRequestMultiError []error

func (m CancelInterviewRequestMultiError) Error() string {
	msgs := make([]string, 0, len(m))
	for _, err := range m {
		msgs = append(msgs, err.Error())
	}
	return strings.Join(msgs, "; ")
}

func (m CancelInterviewRequestMultiError) AllErrors() []error { return m }

type CancelInterviewRequestValidationError struct {
	field  string
	reason string
	cause  error
	key    bool
}

func (e CancelInterviewRequestValidationError) Field() string { return e.field }

func (e CancelInterviewRequestValidationError) Reason() string { return e.reason }

func (e CancelInterviewRequestValidationError) Cause() error { return e.cause }

func (e CancelInterviewRequestValidationError) Key() bool { return e.key }

func (e CancelInterviewRequestValidationError) ErrorName() string {
	return "CancelInterviewRequestValidationError"
}

func (e CancelInterviewRequestValidationError) Error() string {
	cause := ""
	if e.cause != nil {
		cause = fmt.Sprintf(" | caused by: %v", e.cause)
	}

	key := ""
	if e.key {
		key = "key for "
	}

	return fmt.Sprintf(
		"invalid %sCancelInterviewRequest.%s: %s%s",
		key,
		e.field,
		e.reason,
		cause)
}

var _ error = CancelInterviewRequestValidationError{}

var _ interface {
	Field() string
	Reason() string
	Key() bool
	Cause() error
	ErrorName() string
} = CancelInterviewRequestValidationError{}

func (m *CancelInterviewResponse) Validate() error {
	return m.validate(false)
}

func (m *CancelInterviewResponse) ValidateAll() error {
	return m.validate(true)
}

func (m *CancelInterviewResponse) validate(all bool) error {
	if m == nil {
		return nil
	}

	var errors []error

	if len(errors) > 0 {
		return CancelInterviewResponseMultiError(errors)
	}

	return nil
}

type CancelInterviewResponseMultiError []error

func (m CancelInterviewResponseMultiError) Error() string {
	msgs := make([]string, 0, len(m))
	for _, err := range m {
		msgs = append(msgs, err.Error())
	}
	return strings.Join(msgs, "; ")
}

func (m CancelInterviewResponseMultiError) AllErrors() []error { return m }

type CancelInterviewResponseValidationError struct {
	field  string
	reason string
	cause  error
	key    bool
}

func (e CancelInterviewResponseValidationError) Field() string { return e.field }

func (e CancelInterviewResponseValidationError) Reason() string { return e.reason }

func (e CancelInterviewResponseValidationError) Cause() error { return e.cause }

func (e CancelInterviewResponseValidationError) Key() bool { return e.key }

func (e CancelInterviewResponseValidationError) ErrorName() string {
	return "CancelInterviewResponseValidationError"
}

func (e CancelInterviewResponseValidationError) Error() string {
	cause := ""
	if e.cause != nil {
		cause = fmt.Sprintf(" | caused by: %v", e.cause)
	}

	key := ""
	if e.key {
		key = "key for "
	}

	return fmt.Sprintf(
		"invalid %sCancelInterviewResponse.%s: %s%s",
		key,
		e.field,
		e.reason,
		cause)
}

var _ error = CancelInterviewResponseValidationError{}

var _ interface {
	Field() string
	Reason() string
	Key() bool
	Cause() error
	ErrorName() string
} = CancelInterviewResponseValidationError{}

func (m *SubmitFeedbackRequest) Validate() error {
	return m.validate(false)
}

func (m *SubmitFeedbackRequest) ValidateAll() error {
	return m.validate(true)
}

func (m *SubmitFeedbackRequest) validate(all bool) error {
	if m == nil {
		return nil
	}

	var errors []error

	if err := m._validateUuid(m.GetInterviewId()); err != nil {
		err = SubmitFeedbackRequestValidationError{
			field:  "InterviewId",
			reason: "value must be a valid UUID",
			cause:  err,
		}
		if !all {
			return err
		}
		errors = append(errors, err)
	}

	if m.GetExpectedVersion() <= 0 {
		err := SubmitFeedbackRequestValidationError{
			field:  "ExpectedVersion",
			reason: "value must be greater than 0",
		}
		if !all {
			return err
		}
		errors = append(errors, err)
	}

	if val := m.GetScore(); val < 1 || val > 5 {
		err := SubmitFeedbackRequestValidationError{
			field:  "Score",
			reason: "value must be inside range [1, 5]",
		}
		if !all {
			return err
		}
		errors = append(errors, err)
	}

	if len(errors) > 0 {
		return SubmitFeedbackRequestMultiError(errors)
	}

	return nil
}

func (m *SubmitFeedbackRequest) _validateUuid(uuid string) error {
	if matched := _interview_service_uuidPattern.MatchString(uuid); !matched {
		return errors.New("invalid uuid format")
	}

	return nil
}

type SubmitFeedbackRequestMultiError []error

func (m SubmitFeedbackRequestMultiError) Error() string {
	msgs := make([]string, 0, len(m))
	for _, err := range m {
		msgs = append(msgs, err.Error())
	}
	return strings.Join(msgs, "; ")
}

func (m SubmitFeedbackRequestMultiError) AllErrors() []error { return m }

type SubmitFeedbackRequestValidationError struct {
	field  string
	reason string
	cause  error
	key    bool
}

func (e SubmitFeedbackRequestValidationError) Field() string { return e.field }

func (e SubmitFeedbackRequestValidationError) Reason() string { return e.reason }

func (e SubmitFeedbackRequestValidationError) Cause() error { return e.cause }

func (e SubmitFeedbackRequestValidationError) Key() bool { return e.key }

func (e SubmitFeedbackRequestValidationError) ErrorName() string {
	return "SubmitFeedbackRequestValidationError"
}

func (e SubmitFeedbackRequestValidationError) Error() string {
	cause := ""
	if e.cause != nil {
		cause = fmt.Sprintf(" | caused by: %v", e.cause)
	}

	key := ""
	if e.key {
		key = "key for "
	}

	return fmt.Sprintf(
		"invalid %sSubmitFeedbackRequest.%s: %s%s",
		key,
		e.field,
		e.reason,
		cause)
}

var _ error = SubmitFeedbackRequestValidationError{}

var _ interface {
	Field() string
	Reason() string
	Key() bool
	Cause() error
	ErrorName() string
} = SubmitFeedbackRequestValidationError{}

func (m *SubmitFeedbackResponse) Validate() error {
	return m.validate(false)
}

func (m *SubmitFeedbackResponse) ValidateAll() error {
	return m.validate(true)
}

func (m *SubmitFeedbackResponse) validate(all bool) error {
	if m == nil {
		return nil
	}

	var errors []error

	if len(errors) > 0 {
		return SubmitFeedbackResponseMultiError(errors)
	}

	return nil
}

type SubmitFeedbackResponseMultiError []error

func (m SubmitFeedbackResponseMultiError) Error() string {
	msgs := make([]string, 0, len(m))
	for _, err := range m {
		msgs = append(msgs, err.Error())
	}
	return strings.Join(msgs, "; ")
}

func (m SubmitFeedbackResponseMultiError) AllErrors() []error { return m }

type SubmitFeedbackResponseValidationError struct {
	field  string
	reason string
	cause  error
	key    bool
}

func (e SubmitFeedbackResponseValidationError) Field() string { return e.field }

func (e SubmitFeedbackResponseValidationError) Reason() string { return e.reason }

func (e SubmitFeedbackResponseValidationError) Cause() error { return e.cause }

func (e SubmitFeedbackResponseValidationError) Key() bool { return e.key }

func (e SubmitFeedbackResponseValidationError) ErrorName() string {
	return "SubmitFeedbackResponseValidationError"
}

func (e SubmitFeedbackResponseValidationError) Error() string {
	cause := ""
	if e.cause != nil {
		cause = fmt.Sprintf(" | caused by: %v", e.cause)
	}

	key := ""
	if e.key {
		key = "key for "
	}

	return fmt.Sprintf(
		"invalid %sSubmitFeedbackResponse.%s: %s%s",
		key,
		e.field,
		e.reason,
		cause)
}

var _ error = SubmitFeedbackResponseValidationError{}

var _ interface {
	Field() string
	Reason() string
	Key() bool
	Cause() error
	ErrorName() string
} = SubmitFeedbackResponseValidationError{}

func (m *GetInterviewRequest) Validate() error {
	return m.validate(false)
}

func (m *GetInterviewRequest) ValidateAll() error {
	return m.validate(true)
}

func (m *GetInterviewRequest) validate(all bool) error {
	if m == nil {
		return nil
	}

	var errors []error

	if err := m._validateUuid(m.GetInterviewId()); err != nil {
		err = GetInterviewRequestValidationError{
			field:  "InterviewId",
			reason: "value must be a valid UUID",
			cause:  err,
		}
		if !all {
			return err
		}
		errors = append(errors, err)
	}

	if len(errors) > 0 {
		return GetInterviewRequestMultiError(errors)
	}

	return nil
}

func (m *GetInterviewRequest) _validateUuid(uuid string) error {
	if matched := _interview_service_uuidPattern.MatchString(uuid); !matched {
		return errors.New("invalid uuid format")
	}

	return nil
}

type GetInterviewRequestMultiError []error

func (m GetInterviewRequestMultiError) Error() string {
	msgs := make([]string, 0, len(m))
	for _, err := range m {
		msgs = append(msgs, err.Error())
	}
	return strings.Join(msgs, "; ")
}

func (m GetInterviewRequestMultiError) AllErrors() []error { return m }

type GetInterviewRequestValidationError struct {
	field  string
	reason string
	cause  error
	key    bool
}

func (e GetInterviewRequestValidationError) Field() string { return e.field }

func (e GetInterviewRequestValidationError) Reason() string { return e.reason }

func (e GetInterviewRequestValidationError) Cause() error { return e.cause }

func (e GetInterviewRequestValidationError) Key() bool { return e.key }

func (e GetInterviewRequestValidationError) ErrorName() string {
	return "GetInterviewRequestValidationError"
}

func (e GetInterviewRequestValidationError) Error() string {
	cause := ""
	if e.cause != nil {
		cause = fmt.Sprintf(" | caused by: %v", e.cause)
	}

	key := ""
	if e.key {
		key = "key for "
	}

	return fmt.Sprintf(
		"invalid %sGetInterviewRequest.%s: %s%s",
		key,
		e.field,
		e.reason,
		cause)
}

var _ error = GetInterviewRequestValidationError{}

var _ interface {
	Field() string
	Reason() string
	Key() bool
	Cause() error
	ErrorName() string
} = GetInterviewRequestValidationError{}

func (m *GetInterviewResponse) Validate() error {
	return m.validate(false)
}

func (m *GetInterviewResponse) ValidateAll() error {
	return m.validate(true)
}

func (m *GetInterviewResponse) validate(all bool) error {
	if m == nil {
		return nil
	}

	var errors []error

	if all {
		switch v := interface{}(m.GetInterview()).(type) {
		case interface{ ValidateAll() error }:
			if err := v.ValidateAll(); err != nil {
				errors = append(errors, GetInterviewResponseValidationError{
					field:  "Interview",
					reason: "embedded message failed validation",
					cause:  err,
				})
			}
		case interface{ Validate() error }:
			if err := v.Validate(); err != nil {
				errors = append(errors, GetInterviewResponseValidationError{
					field:  "Interview",
					reason: "embedded message failed validation",
					cause:  err,
				})
			}
		}
	} else if v, ok := interface{}(m.GetInterview()).(interface{ Validate() error }); ok {
		if err := v.Validate(); err != nil {
			return GetInterviewResponseValidationError{
				field:  "Interview",
				reason: "embedded message failed validation",
				cause:  err,
			}
		}
	}

	if len(errors) > 0 {
		return GetInterviewResponseMultiError(errors)
	}

	return nil
}

type GetInterviewResponseMultiError []error

func (m GetInterviewResponseMultiError) Error() string {
	msgs := make([]string, 0, len(m))
	for _, err := range m {
		msgs = append(msgs, err.Error())
	}
	return strings.Join(msgs, "; ")
}

func (m GetInterviewResponseMultiError) AllErrors() []error { return m }

type GetInterviewResponseValidationError struct {
	field  string
	reason string
	cause  error
	key    bool
}

func (e GetInterviewResponseValidationError) Field() string { return e.field }

func (e GetInterviewResponseValidationError) Reason() string { return e.reason }

func (e GetInterviewResponseValidationError) Cause() error { return e.cause }

func (e GetInterviewResponseValidationError) Key() bool { return e.key }

func (e GetInterviewResponseValidationError) ErrorName() string {
	return "GetInterviewResponseValidationError"
}

func (e GetInterviewResponseValidationError) Error() string {
	cause := ""
	if e.cause != nil {
		cause = fmt.Sprintf(" | caused by: %v", e.cause)
	}

	key := ""
	if e.key {
		key = "key for "
	}

	return fmt.Sprintf(
		"invalid %sGetInterviewResponse.%s: %s%s",
		key,
		e.field,
		e.reason,
		cause)
}

var _ error = GetInterviewResponseValidationError{}

var _ interface {
	Field() string
	Reason() string
	Key() bool
	Cause() error
	ErrorName() string
} = GetInterviewResponseValidationError{}

func (m *ListInterviewsByApplicationRequest) Validate() error {
	return m.validate(false)
}

func (m *ListInterviewsByApplicationRequest) ValidateAll() error {
	return m.validate(true)
}

func (m *ListInterviewsByApplicationRequest) validate(all bool) error {
	if m == nil {
		return nil
	}

	var errors []error

	if err := m._validateUuid(m.GetApplicationId()); err != nil {
		err = ListInterviewsByApplicationRequestValidationError{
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
		return ListInterviewsByApplicationRequestMultiError(errors)
	}

	return nil
}

func (m *ListInterviewsByApplicationRequest) _validateUuid(uuid string) error {
	if matched := _interview_service_uuidPattern.MatchString(uuid); !matched {
		return errors.New("invalid uuid format")
	}

	return nil
}

type ListInterviewsByApplicationRequestMultiError []error

func (m ListInterviewsByApplicationRequestMultiError) Error() string {
	msgs := make([]string, 0, len(m))
	for _, err := range m {
		msgs = append(msgs, err.Error())
	}
	return strings.Join(msgs, "; ")
}

func (m ListInterviewsByApplicationRequestMultiError) AllErrors() []error { return m }

type ListInterviewsByApplicationRequestValidationError struct {
	field  string
	reason string
	cause  error
	key    bool
}

func (e ListInterviewsByApplicationRequestValidationError) Field() string { return e.field }

func (e ListInterviewsByApplicationRequestValidationError) Reason() string { return e.reason }

func (e ListInterviewsByApplicationRequestValidationError) Cause() error { return e.cause }

func (e ListInterviewsByApplicationRequestValidationError) Key() bool { return e.key }

func (e ListInterviewsByApplicationRequestValidationError) ErrorName() string {
	return "ListInterviewsByApplicationRequestValidationError"
}

func (e ListInterviewsByApplicationRequestValidationError) Error() string {
	cause := ""
	if e.cause != nil {
		cause = fmt.Sprintf(" | caused by: %v", e.cause)
	}

	key := ""
	if e.key {
		key = "key for "
	}

	return fmt.Sprintf(
		"invalid %sListInterviewsByApplicationRequest.%s: %s%s",
		key,
		e.field,
		e.reason,
		cause)
}

var _ error = ListInterviewsByApplicationRequestValidationError{}

var _ interface {
	Field() string
	Reason() string
	Key() bool
	Cause() error
	ErrorName() string
} = ListInterviewsByApplicationRequestValidationError{}

func (m *ListInterviewsByApplicationResponse) Validate() error {
	return m.validate(false)
}

func (m *ListInterviewsByApplicationResponse) ValidateAll() error {
	return m.validate(true)
}

func (m *ListInterviewsByApplicationResponse) validate(all bool) error {
	if m == nil {
		return nil
	}

	var errors []error

	for idx, item := range m.GetInterviews() {
		_, _ = idx, item

		if all {
			switch v := interface{}(item).(type) {
			case interface{ ValidateAll() error }:
				if err := v.ValidateAll(); err != nil {
					errors = append(errors, ListInterviewsByApplicationResponseValidationError{
						field:  fmt.Sprintf("Interviews[%v]", idx),
						reason: "embedded message failed validation",
						cause:  err,
					})
				}
			case interface{ Validate() error }:
				if err := v.Validate(); err != nil {
					errors = append(errors, ListInterviewsByApplicationResponseValidationError{
						field:  fmt.Sprintf("Interviews[%v]", idx),
						reason: "embedded message failed validation",
						cause:  err,
					})
				}
			}
		} else if v, ok := interface{}(item).(interface{ Validate() error }); ok {
			if err := v.Validate(); err != nil {
				return ListInterviewsByApplicationResponseValidationError{
					field:  fmt.Sprintf("Interviews[%v]", idx),
					reason: "embedded message failed validation",
					cause:  err,
				}
			}
		}

	}

	if len(errors) > 0 {
		return ListInterviewsByApplicationResponseMultiError(errors)
	}

	return nil
}

type ListInterviewsByApplicationResponseMultiError []error

func (m ListInterviewsByApplicationResponseMultiError) Error() string {
	msgs := make([]string, 0, len(m))
	for _, err := range m {
		msgs = append(msgs, err.Error())
	}
	return strings.Join(msgs, "; ")
}

func (m ListInterviewsByApplicationResponseMultiError) AllErrors() []error { return m }

type ListInterviewsByApplicationResponseValidationError struct {
	field  string
	reason string
	cause  error
	key    bool
}

func (e ListInterviewsByApplicationResponseValidationError) Field() string { return e.field }

func (e ListInterviewsByApplicationResponseValidationError) Reason() string { return e.reason }

func (e ListInterviewsByApplicationResponseValidationError) Cause() error { return e.cause }

func (e ListInterviewsByApplicationResponseValidationError) Key() bool { return e.key }

func (e ListInterviewsByApplicationResponseValidationError) ErrorName() string {
	return "ListInterviewsByApplicationResponseValidationError"
}

func (e ListInterviewsByApplicationResponseValidationError) Error() string {
	cause := ""
	if e.cause != nil {
		cause = fmt.Sprintf(" | caused by: %v", e.cause)
	}

	key := ""
	if e.key {
		key = "key for "
	}

	return fmt.Sprintf(
		"invalid %sListInterviewsByApplicationResponse.%s: %s%s",
		key,
		e.field,
		e.reason,
		cause)
}

var _ error = ListInterviewsByApplicationResponseValidationError{}

var _ interface {
	Field() string
	Reason() string
	Key() bool
	Cause() error
	ErrorName() string
} = ListInterviewsByApplicationResponseValidationError{}

func (m *GetMeetingAccessRequest) Validate() error {
	return m.validate(false)
}

func (m *GetMeetingAccessRequest) ValidateAll() error {
	return m.validate(true)
}

func (m *GetMeetingAccessRequest) validate(all bool) error {
	if m == nil {
		return nil
	}

	var errors []error

	if err := m._validateUuid(m.GetInterviewId()); err != nil {
		err = GetMeetingAccessRequestValidationError{
			field:  "InterviewId",
			reason: "value must be a valid UUID",
			cause:  err,
		}
		if !all {
			return err
		}
		errors = append(errors, err)
	}

	if len(errors) > 0 {
		return GetMeetingAccessRequestMultiError(errors)
	}

	return nil
}

func (m *GetMeetingAccessRequest) _validateUuid(uuid string) error {
	if matched := _interview_service_uuidPattern.MatchString(uuid); !matched {
		return errors.New("invalid uuid format")
	}

	return nil
}

type GetMeetingAccessRequestMultiError []error

func (m GetMeetingAccessRequestMultiError) Error() string {
	msgs := make([]string, 0, len(m))
	for _, err := range m {
		msgs = append(msgs, err.Error())
	}
	return strings.Join(msgs, "; ")
}

func (m GetMeetingAccessRequestMultiError) AllErrors() []error { return m }

type GetMeetingAccessRequestValidationError struct {
	field  string
	reason string
	cause  error
	key    bool
}

func (e GetMeetingAccessRequestValidationError) Field() string { return e.field }

func (e GetMeetingAccessRequestValidationError) Reason() string { return e.reason }

func (e GetMeetingAccessRequestValidationError) Cause() error { return e.cause }

func (e GetMeetingAccessRequestValidationError) Key() bool { return e.key }

func (e GetMeetingAccessRequestValidationError) ErrorName() string {
	return "GetMeetingAccessRequestValidationError"
}

func (e GetMeetingAccessRequestValidationError) Error() string {
	cause := ""
	if e.cause != nil {
		cause = fmt.Sprintf(" | caused by: %v", e.cause)
	}

	key := ""
	if e.key {
		key = "key for "
	}

	return fmt.Sprintf(
		"invalid %sGetMeetingAccessRequest.%s: %s%s",
		key,
		e.field,
		e.reason,
		cause)
}

var _ error = GetMeetingAccessRequestValidationError{}

var _ interface {
	Field() string
	Reason() string
	Key() bool
	Cause() error
	ErrorName() string
} = GetMeetingAccessRequestValidationError{}

func (m *GetMeetingAccessResponse) Validate() error {
	return m.validate(false)
}

func (m *GetMeetingAccessResponse) ValidateAll() error {
	return m.validate(true)
}

func (m *GetMeetingAccessResponse) validate(all bool) error {
	if m == nil {
		return nil
	}

	var errors []error

	if len(errors) > 0 {
		return GetMeetingAccessResponseMultiError(errors)
	}

	return nil
}

type GetMeetingAccessResponseMultiError []error

func (m GetMeetingAccessResponseMultiError) Error() string {
	msgs := make([]string, 0, len(m))
	for _, err := range m {
		msgs = append(msgs, err.Error())
	}
	return strings.Join(msgs, "; ")
}

func (m GetMeetingAccessResponseMultiError) AllErrors() []error { return m }

type GetMeetingAccessResponseValidationError struct {
	field  string
	reason string
	cause  error
	key    bool
}

func (e GetMeetingAccessResponseValidationError) Field() string { return e.field }

func (e GetMeetingAccessResponseValidationError) Reason() string { return e.reason }

func (e GetMeetingAccessResponseValidationError) Cause() error { return e.cause }

func (e GetMeetingAccessResponseValidationError) Key() bool { return e.key }

func (e GetMeetingAccessResponseValidationError) ErrorName() string {
	return "GetMeetingAccessResponseValidationError"
}

func (e GetMeetingAccessResponseValidationError) Error() string {
	cause := ""
	if e.cause != nil {
		cause = fmt.Sprintf(" | caused by: %v", e.cause)
	}

	key := ""
	if e.key {
		key = "key for "
	}

	return fmt.Sprintf(
		"invalid %sGetMeetingAccessResponse.%s: %s%s",
		key,
		e.field,
		e.reason,
		cause)
}

var _ error = GetMeetingAccessResponseValidationError{}

var _ interface {
	Field() string
	Reason() string
	Key() bool
	Cause() error
	ErrorName() string
} = GetMeetingAccessResponseValidationError{}
