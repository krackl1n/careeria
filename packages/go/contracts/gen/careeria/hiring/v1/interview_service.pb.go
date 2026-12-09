// Code generated. DO NOT EDIT.

package hiringv1

import (
	_ "buf.build/gen/go/bufbuild/protovalidate/protocolbuffers/go/buf/validate"
	_ "github.com/envoyproxy/protoc-gen-validate/validate"
	_ "github.com/grpc-ecosystem/grpc-gateway/v2/protoc-gen-openapiv2/options"
	_ "github.com/krackl1n/careeria/contracts/gen/authentication/policy/v1"
	_ "google.golang.org/genproto/googleapis/api/annotations"
	protoreflect "google.golang.org/protobuf/reflect/protoreflect"
	protoimpl "google.golang.org/protobuf/runtime/protoimpl"
	timestamppb "google.golang.org/protobuf/types/known/timestamppb"
	reflect "reflect"
	sync "sync"
	unsafe "unsafe"
)

const (
	_ = protoimpl.EnforceVersion(20 - protoimpl.MinVersion)

	_ = protoimpl.EnforceVersion(protoimpl.MaxVersion - 20)
)

type InterviewParticipantInput struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	IdentityId    string                 `protobuf:"bytes,1,opt,name=identity_id,json=identityId,proto3" json:"identity_id,omitempty"`
	Role          ParticipantRole        `protobuf:"varint,2,opt,name=role,proto3,enum=careeria.hiring.v1.ParticipantRole" json:"role,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *InterviewParticipantInput) Reset() {
	*x = InterviewParticipantInput{}
	mi := &file_careeria_hiring_v1_interview_service_proto_msgTypes[0]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *InterviewParticipantInput) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*InterviewParticipantInput) ProtoMessage() {}

func (x *InterviewParticipantInput) ProtoReflect() protoreflect.Message {
	mi := &file_careeria_hiring_v1_interview_service_proto_msgTypes[0]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*InterviewParticipantInput) Descriptor() ([]byte, []int) {
	return file_careeria_hiring_v1_interview_service_proto_rawDescGZIP(), []int{0}
}

func (x *InterviewParticipantInput) GetIdentityId() string {
	if x != nil {
		return x.IdentityId
	}
	return ""
}

func (x *InterviewParticipantInput) GetRole() ParticipantRole {
	if x != nil {
		return x.Role
	}
	return ParticipantRole_PARTICIPANT_ROLE_UNSPECIFIED
}

type ScheduleInterviewRequest struct {
	state            protoimpl.MessageState       `protogen:"open.v1"`
	ApplicationId    string                       `protobuf:"bytes,1,opt,name=application_id,json=applicationId,proto3" json:"application_id,omitempty"`
	InterviewType    InterviewType                `protobuf:"varint,2,opt,name=interview_type,json=interviewType,proto3,enum=careeria.hiring.v1.InterviewType" json:"interview_type,omitempty"`
	Format           MeetingFormat                `protobuf:"varint,3,opt,name=format,proto3,enum=careeria.hiring.v1.MeetingFormat" json:"format,omitempty"`
	ScheduledStartAt *timestamppb.Timestamp       `protobuf:"bytes,4,opt,name=scheduled_start_at,json=scheduledStartAt,proto3" json:"scheduled_start_at,omitempty"`
	ScheduledEndAt   *timestamppb.Timestamp       `protobuf:"bytes,5,opt,name=scheduled_end_at,json=scheduledEndAt,proto3" json:"scheduled_end_at,omitempty"`
	Participants     []*InterviewParticipantInput `protobuf:"bytes,6,rep,name=participants,proto3" json:"participants,omitempty"`
	Location         string                       `protobuf:"bytes,7,opt,name=location,proto3" json:"location,omitempty"`
	unknownFields    protoimpl.UnknownFields
	sizeCache        protoimpl.SizeCache
}

func (x *ScheduleInterviewRequest) Reset() {
	*x = ScheduleInterviewRequest{}
	mi := &file_careeria_hiring_v1_interview_service_proto_msgTypes[1]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *ScheduleInterviewRequest) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*ScheduleInterviewRequest) ProtoMessage() {}

func (x *ScheduleInterviewRequest) ProtoReflect() protoreflect.Message {
	mi := &file_careeria_hiring_v1_interview_service_proto_msgTypes[1]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*ScheduleInterviewRequest) Descriptor() ([]byte, []int) {
	return file_careeria_hiring_v1_interview_service_proto_rawDescGZIP(), []int{1}
}

func (x *ScheduleInterviewRequest) GetApplicationId() string {
	if x != nil {
		return x.ApplicationId
	}
	return ""
}

func (x *ScheduleInterviewRequest) GetInterviewType() InterviewType {
	if x != nil {
		return x.InterviewType
	}
	return InterviewType_INTERVIEW_TYPE_UNSPECIFIED
}

func (x *ScheduleInterviewRequest) GetFormat() MeetingFormat {
	if x != nil {
		return x.Format
	}
	return MeetingFormat_MEETING_FORMAT_UNSPECIFIED
}

func (x *ScheduleInterviewRequest) GetScheduledStartAt() *timestamppb.Timestamp {
	if x != nil {
		return x.ScheduledStartAt
	}
	return nil
}

func (x *ScheduleInterviewRequest) GetScheduledEndAt() *timestamppb.Timestamp {
	if x != nil {
		return x.ScheduledEndAt
	}
	return nil
}

func (x *ScheduleInterviewRequest) GetParticipants() []*InterviewParticipantInput {
	if x != nil {
		return x.Participants
	}
	return nil
}

func (x *ScheduleInterviewRequest) GetLocation() string {
	if x != nil {
		return x.Location
	}
	return ""
}

type ScheduleInterviewResponse struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	InterviewId   string                 `protobuf:"bytes,1,opt,name=interview_id,json=interviewId,proto3" json:"interview_id,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *ScheduleInterviewResponse) Reset() {
	*x = ScheduleInterviewResponse{}
	mi := &file_careeria_hiring_v1_interview_service_proto_msgTypes[2]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *ScheduleInterviewResponse) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*ScheduleInterviewResponse) ProtoMessage() {}

func (x *ScheduleInterviewResponse) ProtoReflect() protoreflect.Message {
	mi := &file_careeria_hiring_v1_interview_service_proto_msgTypes[2]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*ScheduleInterviewResponse) Descriptor() ([]byte, []int) {
	return file_careeria_hiring_v1_interview_service_proto_rawDescGZIP(), []int{2}
}

func (x *ScheduleInterviewResponse) GetInterviewId() string {
	if x != nil {
		return x.InterviewId
	}
	return ""
}

type CompleteInterviewRequest struct {
	state           protoimpl.MessageState `protogen:"open.v1"`
	InterviewId     string                 `protobuf:"bytes,1,opt,name=interview_id,json=interviewId,proto3" json:"interview_id,omitempty"`
	ExpectedVersion int64                  `protobuf:"varint,2,opt,name=expected_version,json=expectedVersion,proto3" json:"expected_version,omitempty"`
	unknownFields   protoimpl.UnknownFields
	sizeCache       protoimpl.SizeCache
}

func (x *CompleteInterviewRequest) Reset() {
	*x = CompleteInterviewRequest{}
	mi := &file_careeria_hiring_v1_interview_service_proto_msgTypes[3]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *CompleteInterviewRequest) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*CompleteInterviewRequest) ProtoMessage() {}

func (x *CompleteInterviewRequest) ProtoReflect() protoreflect.Message {
	mi := &file_careeria_hiring_v1_interview_service_proto_msgTypes[3]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*CompleteInterviewRequest) Descriptor() ([]byte, []int) {
	return file_careeria_hiring_v1_interview_service_proto_rawDescGZIP(), []int{3}
}

func (x *CompleteInterviewRequest) GetInterviewId() string {
	if x != nil {
		return x.InterviewId
	}
	return ""
}

func (x *CompleteInterviewRequest) GetExpectedVersion() int64 {
	if x != nil {
		return x.ExpectedVersion
	}
	return 0
}

type CompleteInterviewResponse struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *CompleteInterviewResponse) Reset() {
	*x = CompleteInterviewResponse{}
	mi := &file_careeria_hiring_v1_interview_service_proto_msgTypes[4]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *CompleteInterviewResponse) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*CompleteInterviewResponse) ProtoMessage() {}

func (x *CompleteInterviewResponse) ProtoReflect() protoreflect.Message {
	mi := &file_careeria_hiring_v1_interview_service_proto_msgTypes[4]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*CompleteInterviewResponse) Descriptor() ([]byte, []int) {
	return file_careeria_hiring_v1_interview_service_proto_rawDescGZIP(), []int{4}
}

type CancelInterviewRequest struct {
	state           protoimpl.MessageState `protogen:"open.v1"`
	InterviewId     string                 `protobuf:"bytes,1,opt,name=interview_id,json=interviewId,proto3" json:"interview_id,omitempty"`
	ExpectedVersion int64                  `protobuf:"varint,2,opt,name=expected_version,json=expectedVersion,proto3" json:"expected_version,omitempty"`
	Reason          string                 `protobuf:"bytes,3,opt,name=reason,proto3" json:"reason,omitempty"`
	unknownFields   protoimpl.UnknownFields
	sizeCache       protoimpl.SizeCache
}

func (x *CancelInterviewRequest) Reset() {
	*x = CancelInterviewRequest{}
	mi := &file_careeria_hiring_v1_interview_service_proto_msgTypes[5]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *CancelInterviewRequest) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*CancelInterviewRequest) ProtoMessage() {}

func (x *CancelInterviewRequest) ProtoReflect() protoreflect.Message {
	mi := &file_careeria_hiring_v1_interview_service_proto_msgTypes[5]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*CancelInterviewRequest) Descriptor() ([]byte, []int) {
	return file_careeria_hiring_v1_interview_service_proto_rawDescGZIP(), []int{5}
}

func (x *CancelInterviewRequest) GetInterviewId() string {
	if x != nil {
		return x.InterviewId
	}
	return ""
}

func (x *CancelInterviewRequest) GetExpectedVersion() int64 {
	if x != nil {
		return x.ExpectedVersion
	}
	return 0
}

func (x *CancelInterviewRequest) GetReason() string {
	if x != nil {
		return x.Reason
	}
	return ""
}

type CancelInterviewResponse struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *CancelInterviewResponse) Reset() {
	*x = CancelInterviewResponse{}
	mi := &file_careeria_hiring_v1_interview_service_proto_msgTypes[6]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *CancelInterviewResponse) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*CancelInterviewResponse) ProtoMessage() {}

func (x *CancelInterviewResponse) ProtoReflect() protoreflect.Message {
	mi := &file_careeria_hiring_v1_interview_service_proto_msgTypes[6]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*CancelInterviewResponse) Descriptor() ([]byte, []int) {
	return file_careeria_hiring_v1_interview_service_proto_rawDescGZIP(), []int{6}
}

type SubmitFeedbackRequest struct {
	state           protoimpl.MessageState `protogen:"open.v1"`
	InterviewId     string                 `protobuf:"bytes,1,opt,name=interview_id,json=interviewId,proto3" json:"interview_id,omitempty"`
	ExpectedVersion int64                  `protobuf:"varint,2,opt,name=expected_version,json=expectedVersion,proto3" json:"expected_version,omitempty"`
	Score           int32                  `protobuf:"varint,3,opt,name=score,proto3" json:"score,omitempty"`
	Notes           string                 `protobuf:"bytes,4,opt,name=notes,proto3" json:"notes,omitempty"`
	unknownFields   protoimpl.UnknownFields
	sizeCache       protoimpl.SizeCache
}

func (x *SubmitFeedbackRequest) Reset() {
	*x = SubmitFeedbackRequest{}
	mi := &file_careeria_hiring_v1_interview_service_proto_msgTypes[7]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *SubmitFeedbackRequest) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*SubmitFeedbackRequest) ProtoMessage() {}

func (x *SubmitFeedbackRequest) ProtoReflect() protoreflect.Message {
	mi := &file_careeria_hiring_v1_interview_service_proto_msgTypes[7]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*SubmitFeedbackRequest) Descriptor() ([]byte, []int) {
	return file_careeria_hiring_v1_interview_service_proto_rawDescGZIP(), []int{7}
}

func (x *SubmitFeedbackRequest) GetInterviewId() string {
	if x != nil {
		return x.InterviewId
	}
	return ""
}

func (x *SubmitFeedbackRequest) GetExpectedVersion() int64 {
	if x != nil {
		return x.ExpectedVersion
	}
	return 0
}

func (x *SubmitFeedbackRequest) GetScore() int32 {
	if x != nil {
		return x.Score
	}
	return 0
}

func (x *SubmitFeedbackRequest) GetNotes() string {
	if x != nil {
		return x.Notes
	}
	return ""
}

type SubmitFeedbackResponse struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *SubmitFeedbackResponse) Reset() {
	*x = SubmitFeedbackResponse{}
	mi := &file_careeria_hiring_v1_interview_service_proto_msgTypes[8]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *SubmitFeedbackResponse) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*SubmitFeedbackResponse) ProtoMessage() {}

func (x *SubmitFeedbackResponse) ProtoReflect() protoreflect.Message {
	mi := &file_careeria_hiring_v1_interview_service_proto_msgTypes[8]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*SubmitFeedbackResponse) Descriptor() ([]byte, []int) {
	return file_careeria_hiring_v1_interview_service_proto_rawDescGZIP(), []int{8}
}

type GetInterviewRequest struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	InterviewId   string                 `protobuf:"bytes,1,opt,name=interview_id,json=interviewId,proto3" json:"interview_id,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *GetInterviewRequest) Reset() {
	*x = GetInterviewRequest{}
	mi := &file_careeria_hiring_v1_interview_service_proto_msgTypes[9]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *GetInterviewRequest) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*GetInterviewRequest) ProtoMessage() {}

func (x *GetInterviewRequest) ProtoReflect() protoreflect.Message {
	mi := &file_careeria_hiring_v1_interview_service_proto_msgTypes[9]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*GetInterviewRequest) Descriptor() ([]byte, []int) {
	return file_careeria_hiring_v1_interview_service_proto_rawDescGZIP(), []int{9}
}

func (x *GetInterviewRequest) GetInterviewId() string {
	if x != nil {
		return x.InterviewId
	}
	return ""
}

type GetInterviewResponse struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	Interview     *Interview             `protobuf:"bytes,1,opt,name=interview,proto3" json:"interview,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *GetInterviewResponse) Reset() {
	*x = GetInterviewResponse{}
	mi := &file_careeria_hiring_v1_interview_service_proto_msgTypes[10]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *GetInterviewResponse) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*GetInterviewResponse) ProtoMessage() {}

func (x *GetInterviewResponse) ProtoReflect() protoreflect.Message {
	mi := &file_careeria_hiring_v1_interview_service_proto_msgTypes[10]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*GetInterviewResponse) Descriptor() ([]byte, []int) {
	return file_careeria_hiring_v1_interview_service_proto_rawDescGZIP(), []int{10}
}

func (x *GetInterviewResponse) GetInterview() *Interview {
	if x != nil {
		return x.Interview
	}
	return nil
}

type ListInterviewsByApplicationRequest struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	ApplicationId string                 `protobuf:"bytes,1,opt,name=application_id,json=applicationId,proto3" json:"application_id,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *ListInterviewsByApplicationRequest) Reset() {
	*x = ListInterviewsByApplicationRequest{}
	mi := &file_careeria_hiring_v1_interview_service_proto_msgTypes[11]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *ListInterviewsByApplicationRequest) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*ListInterviewsByApplicationRequest) ProtoMessage() {}

func (x *ListInterviewsByApplicationRequest) ProtoReflect() protoreflect.Message {
	mi := &file_careeria_hiring_v1_interview_service_proto_msgTypes[11]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*ListInterviewsByApplicationRequest) Descriptor() ([]byte, []int) {
	return file_careeria_hiring_v1_interview_service_proto_rawDescGZIP(), []int{11}
}

func (x *ListInterviewsByApplicationRequest) GetApplicationId() string {
	if x != nil {
		return x.ApplicationId
	}
	return ""
}

type ListInterviewsByApplicationResponse struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	Interviews    []*Interview           `protobuf:"bytes,1,rep,name=interviews,proto3" json:"interviews,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *ListInterviewsByApplicationResponse) Reset() {
	*x = ListInterviewsByApplicationResponse{}
	mi := &file_careeria_hiring_v1_interview_service_proto_msgTypes[12]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *ListInterviewsByApplicationResponse) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*ListInterviewsByApplicationResponse) ProtoMessage() {}

func (x *ListInterviewsByApplicationResponse) ProtoReflect() protoreflect.Message {
	mi := &file_careeria_hiring_v1_interview_service_proto_msgTypes[12]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*ListInterviewsByApplicationResponse) Descriptor() ([]byte, []int) {
	return file_careeria_hiring_v1_interview_service_proto_rawDescGZIP(), []int{12}
}

func (x *ListInterviewsByApplicationResponse) GetInterviews() []*Interview {
	if x != nil {
		return x.Interviews
	}
	return nil
}

type GetMeetingAccessRequest struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	InterviewId   string                 `protobuf:"bytes,1,opt,name=interview_id,json=interviewId,proto3" json:"interview_id,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *GetMeetingAccessRequest) Reset() {
	*x = GetMeetingAccessRequest{}
	mi := &file_careeria_hiring_v1_interview_service_proto_msgTypes[13]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *GetMeetingAccessRequest) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*GetMeetingAccessRequest) ProtoMessage() {}

func (x *GetMeetingAccessRequest) ProtoReflect() protoreflect.Message {
	mi := &file_careeria_hiring_v1_interview_service_proto_msgTypes[13]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*GetMeetingAccessRequest) Descriptor() ([]byte, []int) {
	return file_careeria_hiring_v1_interview_service_proto_rawDescGZIP(), []int{13}
}

func (x *GetMeetingAccessRequest) GetInterviewId() string {
	if x != nil {
		return x.InterviewId
	}
	return ""
}

type GetMeetingAccessResponse struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	JoinUrl       string                 `protobuf:"bytes,1,opt,name=join_url,json=joinUrl,proto3" json:"join_url,omitempty"`
	Token         string                 `protobuf:"bytes,2,opt,name=token,proto3" json:"token,omitempty"`
	Instructions  string                 `protobuf:"bytes,3,opt,name=instructions,proto3" json:"instructions,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *GetMeetingAccessResponse) Reset() {
	*x = GetMeetingAccessResponse{}
	mi := &file_careeria_hiring_v1_interview_service_proto_msgTypes[14]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *GetMeetingAccessResponse) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*GetMeetingAccessResponse) ProtoMessage() {}

func (x *GetMeetingAccessResponse) ProtoReflect() protoreflect.Message {
	mi := &file_careeria_hiring_v1_interview_service_proto_msgTypes[14]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*GetMeetingAccessResponse) Descriptor() ([]byte, []int) {
	return file_careeria_hiring_v1_interview_service_proto_rawDescGZIP(), []int{14}
}

func (x *GetMeetingAccessResponse) GetJoinUrl() string {
	if x != nil {
		return x.JoinUrl
	}
	return ""
}

func (x *GetMeetingAccessResponse) GetToken() string {
	if x != nil {
		return x.Token
	}
	return ""
}

func (x *GetMeetingAccessResponse) GetInstructions() string {
	if x != nil {
		return x.Instructions
	}
	return ""
}

var File_careeria_hiring_v1_interview_service_proto protoreflect.FileDescriptor

const file_careeria_hiring_v1_interview_service_proto_rawDesc = "" +
	"\n" +
	"*careeria/hiring/v1/interview_service.proto\x12\x12careeria.hiring.v1\x1a%authentication/policy/v1/policy.proto\x1a\x1bbuf/validate/validate.proto\x1a\x1fcareeria/hiring/v1/hiring.proto\x1a\x1cgoogle/api/annotations.proto\x1a\x1fgoogle/api/field_behavior.proto\x1a\x1fgoogle/protobuf/timestamp.proto\x1a.protoc-gen-openapiv2/options/annotations.proto\x1a\x17validate/validate.proto\"\x91\x01\n" +
	"\x19InterviewParticipantInput\x12,\n" +
	"\videntity_id\x18\x01 \x01(\tB\v\xe0A\x02\xfaB\x05r\x03\xb0\x01\x01R\n" +
	"identityId\x12F\n" +
	"\x04role\x18\x02 \x01(\x0e2#.careeria.hiring.v1.ParticipantRoleB\r\xe0A\x02\xfaB\a\x82\x01\x04\x10\x01 \x00R\x04role\"\xfe\x06\n" +
	"\x18ScheduleInterviewRequest\x122\n" +
	"\x0eapplication_id\x18\x01 \x01(\tB\v\xe0A\x02\xfaB\x05r\x03\xb0\x01\x01R\rapplicationId\x12W\n" +
	"\x0einterview_type\x18\x02 \x01(\x0e2!.careeria.hiring.v1.InterviewTypeB\r\xe0A\x02\xfaB\a\x82\x01\x04\x10\x01 \x00R\rinterviewType\x12H\n" +
	"\x06format\x18\x03 \x01(\x0e2!.careeria.hiring.v1.MeetingFormatB\r\xe0A\x02\xfaB\a\x82\x01\x04\x10\x01 \x00R\x06format\x12U\n" +
	"\x12scheduled_start_at\x18\x04 \x01(\v2\x1a.google.protobuf.TimestampB\v\xe0A\x02\xfaB\x05\xb2\x01\x02\b\x01R\x10scheduledStartAt\x12Q\n" +
	"\x10scheduled_end_at\x18\x05 \x01(\v2\x1a.google.protobuf.TimestampB\v\xe0A\x02\xfaB\x05\xb2\x01\x02\b\x01R\x0escheduledEndAt\x12^\n" +
	"\fparticipants\x18\x06 \x03(\v2-.careeria.hiring.v1.InterviewParticipantInputB\v\xe0A\x02\xfaB\x05\x92\x01\x02\b\x01R\fparticipants\x12\x1a\n" +
	"\blocation\x18\a \x01(\tR\blocation:\xe4\x02\xbaH\xe0\x02\x1a\xb1\x01\n" +
	"\x19hiring.interview.interval\x12%interview end must be after its start\x1amhas(this.scheduled_start_at) && has(this.scheduled_end_at) && this.scheduled_end_at > this.scheduled_start_at\x1a\xa9\x01\n" +
	"\x1dhiring.interview.participants\x12%participant identities must be unique\x1aathis.participants.all(p, this.participants.filter(q, q.identity_id == p.identity_id).size() == 1)\">\n" +
	"\x19ScheduleInterviewResponse\x12!\n" +
	"\finterview_id\x18\x01 \x01(\tR\vinterviewId\"\x81\x01\n" +
	"\x18CompleteInterviewRequest\x12.\n" +
	"\finterview_id\x18\x01 \x01(\tB\v\xe0A\x02\xfaB\x05r\x03\xb0\x01\x01R\vinterviewId\x125\n" +
	"\x10expected_version\x18\x02 \x01(\x03B\n" +
	"\xe0A\x02\xfaB\x04\"\x02 \x00R\x0fexpectedVersion\"\x1b\n" +
	"\x19CompleteInterviewResponse\"\x97\x01\n" +
	"\x16CancelInterviewRequest\x12.\n" +
	"\finterview_id\x18\x01 \x01(\tB\v\xe0A\x02\xfaB\x05r\x03\xb0\x01\x01R\vinterviewId\x125\n" +
	"\x10expected_version\x18\x02 \x01(\x03B\n" +
	"\xe0A\x02\xfaB\x04\"\x02 \x00R\x0fexpectedVersion\x12\x16\n" +
	"\x06reason\x18\x03 \x01(\tR\x06reason\"\x19\n" +
	"\x17CancelInterviewResponse\"\xb8\x01\n" +
	"\x15SubmitFeedbackRequest\x12.\n" +
	"\finterview_id\x18\x01 \x01(\tB\v\xe0A\x02\xfaB\x05r\x03\xb0\x01\x01R\vinterviewId\x125\n" +
	"\x10expected_version\x18\x02 \x01(\x03B\n" +
	"\xe0A\x02\xfaB\x04\"\x02 \x00R\x0fexpectedVersion\x12\"\n" +
	"\x05score\x18\x03 \x01(\x05B\f\xe0A\x02\xfaB\x06\x1a\x04\x18\x05(\x01R\x05score\x12\x14\n" +
	"\x05notes\x18\x04 \x01(\tR\x05notes\"\x18\n" +
	"\x16SubmitFeedbackResponse\"E\n" +
	"\x13GetInterviewRequest\x12.\n" +
	"\finterview_id\x18\x01 \x01(\tB\v\xe0A\x02\xfaB\x05r\x03\xb0\x01\x01R\vinterviewId\"S\n" +
	"\x14GetInterviewResponse\x12;\n" +
	"\tinterview\x18\x01 \x01(\v2\x1d.careeria.hiring.v1.InterviewR\tinterview\"X\n" +
	"\"ListInterviewsByApplicationRequest\x122\n" +
	"\x0eapplication_id\x18\x01 \x01(\tB\v\xe0A\x02\xfaB\x05r\x03\xb0\x01\x01R\rapplicationId\"d\n" +
	"#ListInterviewsByApplicationResponse\x12=\n" +
	"\n" +
	"interviews\x18\x01 \x03(\v2\x1d.careeria.hiring.v1.InterviewR\n" +
	"interviews\"I\n" +
	"\x17GetMeetingAccessRequest\x12.\n" +
	"\finterview_id\x18\x01 \x01(\tB\v\xe0A\x02\xfaB\x05r\x03\xb0\x01\x01R\vinterviewId\"o\n" +
	"\x18GetMeetingAccessResponse\x12\x19\n" +
	"\bjoin_url\x18\x01 \x01(\tR\ajoinUrl\x12\x14\n" +
	"\x05token\x18\x02 \x01(\tR\x05token\x12\"\n" +
	"\finstructions\x18\x03 \x01(\tR\finstructions2\xe5\x14\n" +
	"\x10InterviewService\x12\x84\x03\n" +
	"\x11ScheduleInterview\x12,.careeria.hiring.v1.ScheduleInterviewRequest\x1a-.careeria.hiring.v1.ScheduleInterviewResponse\"\x91\x02\x92A\xc7\x01\n" +
	"\x10Hiring Interview\x12#Назначить интервью\x1auПланирует интервью и его участников в допустимом этапе отклика.*\x17HiringScheduleInterview\x88\xb5\x18\x01\x82\xd3\xe4\x93\x02<:\x01*\"7/api/v1/hiring/applications/{application_id}/interviews\x12\xef\x02\n" +
	"\x11CompleteInterview\x12,.careeria.hiring.v1.CompleteInterviewRequest\x1a-.careeria.hiring.v1.CompleteInterviewResponse\"\xfc\x01\x92A\xb8\x01\n" +
	"\x10Hiring Interview\x12#Завершить интервью\x1afЗавершает запланированное интервью с проверкой версии.*\x17HiringCompleteInterview\x88\xb5\x18\x01\x82\xd3\xe4\x93\x026:\x01*\"1/api/v1/hiring/interviews/{interview_id}/complete\x12\xd7\x02\n" +
	"\x0fCancelInterview\x12*.careeria.hiring.v1.CancelInterviewRequest\x1a+.careeria.hiring.v1.CancelInterviewResponse\"\xea\x01\x92A\xa8\x01\n" +
	"\x10Hiring Interview\x12!Отменить интервью\x1aZОтменяет интервью и освобождает комнату встречи.*\x15HiringCancelInterview\x88\xb5\x18\x01\x82\xd3\xe4\x93\x024:\x01*\"//api/v1/hiring/interviews/{interview_id}/cancel\x12\xe9\x02\n" +
	"\x0eSubmitFeedback\x12).careeria.hiring.v1.SubmitFeedbackRequest\x1a*.careeria.hiring.v1.SubmitFeedbackResponse\"\xff\x01\x92A\xbb\x01\n" +
	"\x10Hiring Interview\x12.Оставить оценку интервью\x1aaНазначенный участник с правом оценки оставляет feedback.*\x14HiringSubmitFeedback\x88\xb5\x18\x01\x82\xd3\xe4\x93\x026:\x01*\"1/api/v1/hiring/interviews/{interview_id}/feedback\x12\xeb\x02\n" +
	"\fGetInterview\x12'.careeria.hiring.v1.GetInterviewRequest\x1a(.careeria.hiring.v1.GetInterviewResponse\"\x87\x02\x92A\xcf\x01\n" +
	"\x10Hiring Interview\x127Получить сведения об интервью\x1anВозвращает интервью и feedback после проверки права управления.*\x12HiringGetInterview\x88\xb5\x18\x01\x82\xd3\xe4\x93\x02*\x12(/api/v1/hiring/interviews/{interview_id}\x12\x8b\x03\n" +
	"\x1bListInterviewsByApplication\x126.careeria.hiring.v1.ListInterviewsByApplicationRequest\x1a7.careeria.hiring.v1.ListInterviewsByApplicationResponse\"\xfa\x01\x92A\xb3\x01\n" +
	"\x10Hiring Interview\x120Получить интервью отклика\x1aJВозвращает интервью доступного отклика.*!HiringListInterviewsByApplication\x88\xb5\x18\x01\x82\xd3\xe4\x93\x029\x127/api/v1/hiring/applications/{application_id}/interviews\x12\x95\x03\n" +
	"\x10GetMeetingAccess\x12+.careeria.hiring.v1.GetMeetingAccessRequest\x1a,.careeria.hiring.v1.GetMeetingAccessResponse\"\xa5\x02\x92A\xe6\x01\n" +
	"\x10Hiring Interview\x12/Получить доступ к встрече\x1a\x88\x01Выдаёт назначенному участнику параметры входа в запланированную встречу.*\x16HiringGetMeetingAccess\x88\xb5\x18\x01\x82\xd3\xe4\x93\x021\x12//api/v1/hiring/interviews/{interview_id}/accessBHZFgithub.com/krackl1n/careeria/contracts/gen/careeria/hiring/v1;hiringv1b\x06proto3"

var (
	file_careeria_hiring_v1_interview_service_proto_rawDescOnce sync.Once
	file_careeria_hiring_v1_interview_service_proto_rawDescData []byte
)

func file_careeria_hiring_v1_interview_service_proto_rawDescGZIP() []byte {
	file_careeria_hiring_v1_interview_service_proto_rawDescOnce.Do(func() {
		file_careeria_hiring_v1_interview_service_proto_rawDescData = protoimpl.X.CompressGZIP(unsafe.Slice(unsafe.StringData(file_careeria_hiring_v1_interview_service_proto_rawDesc), len(file_careeria_hiring_v1_interview_service_proto_rawDesc)))
	})
	return file_careeria_hiring_v1_interview_service_proto_rawDescData
}

var file_careeria_hiring_v1_interview_service_proto_msgTypes = make([]protoimpl.MessageInfo, 15)
var file_careeria_hiring_v1_interview_service_proto_goTypes = []any{
	(*InterviewParticipantInput)(nil),
	(*ScheduleInterviewRequest)(nil),
	(*ScheduleInterviewResponse)(nil),
	(*CompleteInterviewRequest)(nil),
	(*CompleteInterviewResponse)(nil),
	(*CancelInterviewRequest)(nil),
	(*CancelInterviewResponse)(nil),
	(*SubmitFeedbackRequest)(nil),
	(*SubmitFeedbackResponse)(nil),
	(*GetInterviewRequest)(nil),
	(*GetInterviewResponse)(nil),
	(*ListInterviewsByApplicationRequest)(nil),
	(*ListInterviewsByApplicationResponse)(nil),
	(*GetMeetingAccessRequest)(nil),
	(*GetMeetingAccessResponse)(nil),
	(ParticipantRole)(0),
	(InterviewType)(0),
	(MeetingFormat)(0),
	(*timestamppb.Timestamp)(nil),
	(*Interview)(nil),
}
var file_careeria_hiring_v1_interview_service_proto_depIdxs = []int32{
	15,
	16,
	17,
	18,
	18,
	0,
	19,
	19,
	1,
	3,
	5,
	7,
	9,
	11,
	13,
	2,
	4,
	6,
	8,
	10,
	12,
	14,
	15,
	8,
	8,
	8,
	0,
}

func init() { file_careeria_hiring_v1_interview_service_proto_init() }
func file_careeria_hiring_v1_interview_service_proto_init() {
	if File_careeria_hiring_v1_interview_service_proto != nil {
		return
	}
	file_careeria_hiring_v1_hiring_proto_init()
	type x struct{}
	out := protoimpl.TypeBuilder{
		File: protoimpl.DescBuilder{
			GoPackagePath: reflect.TypeOf(x{}).PkgPath(),
			RawDescriptor: unsafe.Slice(unsafe.StringData(file_careeria_hiring_v1_interview_service_proto_rawDesc), len(file_careeria_hiring_v1_interview_service_proto_rawDesc)),
			NumEnums:      0,
			NumMessages:   15,
			NumExtensions: 0,
			NumServices:   1,
		},
		GoTypes:           file_careeria_hiring_v1_interview_service_proto_goTypes,
		DependencyIndexes: file_careeria_hiring_v1_interview_service_proto_depIdxs,
		MessageInfos:      file_careeria_hiring_v1_interview_service_proto_msgTypes,
	}.Build()
	File_careeria_hiring_v1_interview_service_proto = out.File
	file_careeria_hiring_v1_interview_service_proto_goTypes = nil
	file_careeria_hiring_v1_interview_service_proto_depIdxs = nil
}
