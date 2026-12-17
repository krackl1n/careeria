// Code generated. DO NOT EDIT.

package hiringv1

import (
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

type PipelineStage int32

const (
	PipelineStage_PIPELINE_STAGE_UNSPECIFIED     PipelineStage = 0
	PipelineStage_PIPELINE_STAGE_APPLIED         PipelineStage = 1
	PipelineStage_PIPELINE_STAGE_SCREENING       PipelineStage = 2
	PipelineStage_PIPELINE_STAGE_TECH_ASSESSMENT PipelineStage = 3
	PipelineStage_PIPELINE_STAGE_INTERVIEW       PipelineStage = 4
	PipelineStage_PIPELINE_STAGE_OFFER_PENDING   PipelineStage = 5
	PipelineStage_PIPELINE_STAGE_OFFER_ACCEPTED  PipelineStage = 6
	PipelineStage_PIPELINE_STAGE_HIRED           PipelineStage = 7
	PipelineStage_PIPELINE_STAGE_REJECTED        PipelineStage = 8
	PipelineStage_PIPELINE_STAGE_WITHDRAWN       PipelineStage = 9
)

var (
	PipelineStage_name = map[int32]string{
		0: "PIPELINE_STAGE_UNSPECIFIED",
		1: "PIPELINE_STAGE_APPLIED",
		2: "PIPELINE_STAGE_SCREENING",
		3: "PIPELINE_STAGE_TECH_ASSESSMENT",
		4: "PIPELINE_STAGE_INTERVIEW",
		5: "PIPELINE_STAGE_OFFER_PENDING",
		6: "PIPELINE_STAGE_OFFER_ACCEPTED",
		7: "PIPELINE_STAGE_HIRED",
		8: "PIPELINE_STAGE_REJECTED",
		9: "PIPELINE_STAGE_WITHDRAWN",
	}
	PipelineStage_value = map[string]int32{
		"PIPELINE_STAGE_UNSPECIFIED":     0,
		"PIPELINE_STAGE_APPLIED":         1,
		"PIPELINE_STAGE_SCREENING":       2,
		"PIPELINE_STAGE_TECH_ASSESSMENT": 3,
		"PIPELINE_STAGE_INTERVIEW":       4,
		"PIPELINE_STAGE_OFFER_PENDING":   5,
		"PIPELINE_STAGE_OFFER_ACCEPTED":  6,
		"PIPELINE_STAGE_HIRED":           7,
		"PIPELINE_STAGE_REJECTED":        8,
		"PIPELINE_STAGE_WITHDRAWN":       9,
	}
)

func (x PipelineStage) Enum() *PipelineStage {
	p := new(PipelineStage)
	*p = x
	return p
}

func (x PipelineStage) String() string {
	return protoimpl.X.EnumStringOf(x.Descriptor(), protoreflect.EnumNumber(x))
}

func (PipelineStage) Descriptor() protoreflect.EnumDescriptor {
	return file_careeria_hiring_v1_hiring_proto_enumTypes[0].Descriptor()
}

func (PipelineStage) Type() protoreflect.EnumType {
	return &file_careeria_hiring_v1_hiring_proto_enumTypes[0]
}

func (x PipelineStage) Number() protoreflect.EnumNumber {
	return protoreflect.EnumNumber(x)
}

func (PipelineStage) EnumDescriptor() ([]byte, []int) {
	return file_careeria_hiring_v1_hiring_proto_rawDescGZIP(), []int{0}
}

type InterviewStatus int32

const (
	InterviewStatus_INTERVIEW_STATUS_UNSPECIFIED InterviewStatus = 0
	InterviewStatus_INTERVIEW_STATUS_SCHEDULED   InterviewStatus = 1
	InterviewStatus_INTERVIEW_STATUS_COMPLETED   InterviewStatus = 2
	InterviewStatus_INTERVIEW_STATUS_CANCELLED   InterviewStatus = 3
)

var (
	InterviewStatus_name = map[int32]string{
		0: "INTERVIEW_STATUS_UNSPECIFIED",
		1: "INTERVIEW_STATUS_SCHEDULED",
		2: "INTERVIEW_STATUS_COMPLETED",
		3: "INTERVIEW_STATUS_CANCELLED",
	}
	InterviewStatus_value = map[string]int32{
		"INTERVIEW_STATUS_UNSPECIFIED": 0,
		"INTERVIEW_STATUS_SCHEDULED":   1,
		"INTERVIEW_STATUS_COMPLETED":   2,
		"INTERVIEW_STATUS_CANCELLED":   3,
	}
)

func (x InterviewStatus) Enum() *InterviewStatus {
	p := new(InterviewStatus)
	*p = x
	return p
}

func (x InterviewStatus) String() string {
	return protoimpl.X.EnumStringOf(x.Descriptor(), protoreflect.EnumNumber(x))
}

func (InterviewStatus) Descriptor() protoreflect.EnumDescriptor {
	return file_careeria_hiring_v1_hiring_proto_enumTypes[1].Descriptor()
}

func (InterviewStatus) Type() protoreflect.EnumType {
	return &file_careeria_hiring_v1_hiring_proto_enumTypes[1]
}

func (x InterviewStatus) Number() protoreflect.EnumNumber {
	return protoreflect.EnumNumber(x)
}

func (InterviewStatus) EnumDescriptor() ([]byte, []int) {
	return file_careeria_hiring_v1_hiring_proto_rawDescGZIP(), []int{1}
}

type InterviewType int32

const (
	InterviewType_INTERVIEW_TYPE_UNSPECIFIED   InterviewType = 0
	InterviewType_INTERVIEW_TYPE_SCREENING     InterviewType = 1
	InterviewType_INTERVIEW_TYPE_TECHNICAL     InterviewType = 2
	InterviewType_INTERVIEW_TYPE_SYSTEM_DESIGN InterviewType = 3
	InterviewType_INTERVIEW_TYPE_BEHAVIORAL    InterviewType = 4
	InterviewType_INTERVIEW_TYPE_BAR_RAISER    InterviewType = 5
	InterviewType_INTERVIEW_TYPE_EXECUTIVE     InterviewType = 6
)

var (
	InterviewType_name = map[int32]string{
		0: "INTERVIEW_TYPE_UNSPECIFIED",
		1: "INTERVIEW_TYPE_SCREENING",
		2: "INTERVIEW_TYPE_TECHNICAL",
		3: "INTERVIEW_TYPE_SYSTEM_DESIGN",
		4: "INTERVIEW_TYPE_BEHAVIORAL",
		5: "INTERVIEW_TYPE_BAR_RAISER",
		6: "INTERVIEW_TYPE_EXECUTIVE",
	}
	InterviewType_value = map[string]int32{
		"INTERVIEW_TYPE_UNSPECIFIED":   0,
		"INTERVIEW_TYPE_SCREENING":     1,
		"INTERVIEW_TYPE_TECHNICAL":     2,
		"INTERVIEW_TYPE_SYSTEM_DESIGN": 3,
		"INTERVIEW_TYPE_BEHAVIORAL":    4,
		"INTERVIEW_TYPE_BAR_RAISER":    5,
		"INTERVIEW_TYPE_EXECUTIVE":     6,
	}
)

func (x InterviewType) Enum() *InterviewType {
	p := new(InterviewType)
	*p = x
	return p
}

func (x InterviewType) String() string {
	return protoimpl.X.EnumStringOf(x.Descriptor(), protoreflect.EnumNumber(x))
}

func (InterviewType) Descriptor() protoreflect.EnumDescriptor {
	return file_careeria_hiring_v1_hiring_proto_enumTypes[2].Descriptor()
}

func (InterviewType) Type() protoreflect.EnumType {
	return &file_careeria_hiring_v1_hiring_proto_enumTypes[2]
}

func (x InterviewType) Number() protoreflect.EnumNumber {
	return protoreflect.EnumNumber(x)
}

func (InterviewType) EnumDescriptor() ([]byte, []int) {
	return file_careeria_hiring_v1_hiring_proto_rawDescGZIP(), []int{2}
}

type MeetingFormat int32

const (
	MeetingFormat_MEETING_FORMAT_UNSPECIFIED    MeetingFormat = 0
	MeetingFormat_MEETING_FORMAT_ONLINE_LIVEKIT MeetingFormat = 1
	MeetingFormat_MEETING_FORMAT_ONSITE         MeetingFormat = 2
	MeetingFormat_MEETING_FORMAT_EXTERNAL_LINK  MeetingFormat = 3
)

var (
	MeetingFormat_name = map[int32]string{
		0: "MEETING_FORMAT_UNSPECIFIED",
		1: "MEETING_FORMAT_ONLINE_LIVEKIT",
		2: "MEETING_FORMAT_ONSITE",
		3: "MEETING_FORMAT_EXTERNAL_LINK",
	}
	MeetingFormat_value = map[string]int32{
		"MEETING_FORMAT_UNSPECIFIED":    0,
		"MEETING_FORMAT_ONLINE_LIVEKIT": 1,
		"MEETING_FORMAT_ONSITE":         2,
		"MEETING_FORMAT_EXTERNAL_LINK":  3,
	}
)

func (x MeetingFormat) Enum() *MeetingFormat {
	p := new(MeetingFormat)
	*p = x
	return p
}

func (x MeetingFormat) String() string {
	return protoimpl.X.EnumStringOf(x.Descriptor(), protoreflect.EnumNumber(x))
}

func (MeetingFormat) Descriptor() protoreflect.EnumDescriptor {
	return file_careeria_hiring_v1_hiring_proto_enumTypes[3].Descriptor()
}

func (MeetingFormat) Type() protoreflect.EnumType {
	return &file_careeria_hiring_v1_hiring_proto_enumTypes[3]
}

func (x MeetingFormat) Number() protoreflect.EnumNumber {
	return protoreflect.EnumNumber(x)
}

func (MeetingFormat) EnumDescriptor() ([]byte, []int) {
	return file_careeria_hiring_v1_hiring_proto_rawDescGZIP(), []int{3}
}

type ParticipantRole int32

const (
	ParticipantRole_PARTICIPANT_ROLE_UNSPECIFIED      ParticipantRole = 0
	ParticipantRole_PARTICIPANT_ROLE_LEAD_INTERVIEWER ParticipantRole = 1
	ParticipantRole_PARTICIPANT_ROLE_INTERVIEWER      ParticipantRole = 2
	ParticipantRole_PARTICIPANT_ROLE_HIRING_MANAGER   ParticipantRole = 3
	ParticipantRole_PARTICIPANT_ROLE_RECRUITER        ParticipantRole = 4
	ParticipantRole_PARTICIPANT_ROLE_BAR_RAISER       ParticipantRole = 5
	ParticipantRole_PARTICIPANT_ROLE_OBSERVER         ParticipantRole = 6
	ParticipantRole_PARTICIPANT_ROLE_CANDIDATE        ParticipantRole = 7
)

var (
	ParticipantRole_name = map[int32]string{
		0: "PARTICIPANT_ROLE_UNSPECIFIED",
		1: "PARTICIPANT_ROLE_LEAD_INTERVIEWER",
		2: "PARTICIPANT_ROLE_INTERVIEWER",
		3: "PARTICIPANT_ROLE_HIRING_MANAGER",
		4: "PARTICIPANT_ROLE_RECRUITER",
		5: "PARTICIPANT_ROLE_BAR_RAISER",
		6: "PARTICIPANT_ROLE_OBSERVER",
		7: "PARTICIPANT_ROLE_CANDIDATE",
	}
	ParticipantRole_value = map[string]int32{
		"PARTICIPANT_ROLE_UNSPECIFIED":      0,
		"PARTICIPANT_ROLE_LEAD_INTERVIEWER": 1,
		"PARTICIPANT_ROLE_INTERVIEWER":      2,
		"PARTICIPANT_ROLE_HIRING_MANAGER":   3,
		"PARTICIPANT_ROLE_RECRUITER":        4,
		"PARTICIPANT_ROLE_BAR_RAISER":       5,
		"PARTICIPANT_ROLE_OBSERVER":         6,
		"PARTICIPANT_ROLE_CANDIDATE":        7,
	}
)

func (x ParticipantRole) Enum() *ParticipantRole {
	p := new(ParticipantRole)
	*p = x
	return p
}

func (x ParticipantRole) String() string {
	return protoimpl.X.EnumStringOf(x.Descriptor(), protoreflect.EnumNumber(x))
}

func (ParticipantRole) Descriptor() protoreflect.EnumDescriptor {
	return file_careeria_hiring_v1_hiring_proto_enumTypes[4].Descriptor()
}

func (ParticipantRole) Type() protoreflect.EnumType {
	return &file_careeria_hiring_v1_hiring_proto_enumTypes[4]
}

func (x ParticipantRole) Number() protoreflect.EnumNumber {
	return protoreflect.EnumNumber(x)
}

func (ParticipantRole) EnumDescriptor() ([]byte, []int) {
	return file_careeria_hiring_v1_hiring_proto_rawDescGZIP(), []int{4}
}

type OfferStatus int32

const (
	OfferStatus_OFFER_STATUS_UNSPECIFIED OfferStatus = 0
	OfferStatus_OFFER_STATUS_DRAFT       OfferStatus = 1
	OfferStatus_OFFER_STATUS_SENT        OfferStatus = 2
	OfferStatus_OFFER_STATUS_ACCEPTED    OfferStatus = 3
	OfferStatus_OFFER_STATUS_DECLINED    OfferStatus = 4
	OfferStatus_OFFER_STATUS_EXPIRED     OfferStatus = 5
	OfferStatus_OFFER_STATUS_REVOKED     OfferStatus = 6
)

var (
	OfferStatus_name = map[int32]string{
		0: "OFFER_STATUS_UNSPECIFIED",
		1: "OFFER_STATUS_DRAFT",
		2: "OFFER_STATUS_SENT",
		3: "OFFER_STATUS_ACCEPTED",
		4: "OFFER_STATUS_DECLINED",
		5: "OFFER_STATUS_EXPIRED",
		6: "OFFER_STATUS_REVOKED",
	}
	OfferStatus_value = map[string]int32{
		"OFFER_STATUS_UNSPECIFIED": 0,
		"OFFER_STATUS_DRAFT":       1,
		"OFFER_STATUS_SENT":        2,
		"OFFER_STATUS_ACCEPTED":    3,
		"OFFER_STATUS_DECLINED":    4,
		"OFFER_STATUS_EXPIRED":     5,
		"OFFER_STATUS_REVOKED":     6,
	}
)

func (x OfferStatus) Enum() *OfferStatus {
	p := new(OfferStatus)
	*p = x
	return p
}

func (x OfferStatus) String() string {
	return protoimpl.X.EnumStringOf(x.Descriptor(), protoreflect.EnumNumber(x))
}

func (OfferStatus) Descriptor() protoreflect.EnumDescriptor {
	return file_careeria_hiring_v1_hiring_proto_enumTypes[5].Descriptor()
}

func (OfferStatus) Type() protoreflect.EnumType {
	return &file_careeria_hiring_v1_hiring_proto_enumTypes[5]
}

func (x OfferStatus) Number() protoreflect.EnumNumber {
	return protoreflect.EnumNumber(x)
}

func (OfferStatus) EnumDescriptor() ([]byte, []int) {
	return file_careeria_hiring_v1_hiring_proto_rawDescGZIP(), []int{5}
}

type RejectCode int32

const (
	RejectCode_REJECT_CODE_UNSPECIFIED        RejectCode = 0
	RejectCode_REJECT_CODE_NOT_QUALIFIED      RejectCode = 1
	RejectCode_REJECT_CODE_ASSESSMENT_FAILED  RejectCode = 2
	RejectCode_REJECT_CODE_CULTURE_MISMATCH   RejectCode = 3
	RejectCode_REJECT_CODE_CANDIDATE_WITHDREW RejectCode = 4
	RejectCode_REJECT_CODE_VACANCY_CLOSED     RejectCode = 5
	RejectCode_REJECT_CODE_OVERQUALIFIED      RejectCode = 6
	RejectCode_REJECT_CODE_OTHER              RejectCode = 7
)

var (
	RejectCode_name = map[int32]string{
		0: "REJECT_CODE_UNSPECIFIED",
		1: "REJECT_CODE_NOT_QUALIFIED",
		2: "REJECT_CODE_ASSESSMENT_FAILED",
		3: "REJECT_CODE_CULTURE_MISMATCH",
		4: "REJECT_CODE_CANDIDATE_WITHDREW",
		5: "REJECT_CODE_VACANCY_CLOSED",
		6: "REJECT_CODE_OVERQUALIFIED",
		7: "REJECT_CODE_OTHER",
	}
	RejectCode_value = map[string]int32{
		"REJECT_CODE_UNSPECIFIED":        0,
		"REJECT_CODE_NOT_QUALIFIED":      1,
		"REJECT_CODE_ASSESSMENT_FAILED":  2,
		"REJECT_CODE_CULTURE_MISMATCH":   3,
		"REJECT_CODE_CANDIDATE_WITHDREW": 4,
		"REJECT_CODE_VACANCY_CLOSED":     5,
		"REJECT_CODE_OVERQUALIFIED":      6,
		"REJECT_CODE_OTHER":              7,
	}
)

func (x RejectCode) Enum() *RejectCode {
	p := new(RejectCode)
	*p = x
	return p
}

func (x RejectCode) String() string {
	return protoimpl.X.EnumStringOf(x.Descriptor(), protoreflect.EnumNumber(x))
}

func (RejectCode) Descriptor() protoreflect.EnumDescriptor {
	return file_careeria_hiring_v1_hiring_proto_enumTypes[6].Descriptor()
}

func (RejectCode) Type() protoreflect.EnumType {
	return &file_careeria_hiring_v1_hiring_proto_enumTypes[6]
}

func (x RejectCode) Number() protoreflect.EnumNumber {
	return protoreflect.EnumNumber(x)
}

func (RejectCode) EnumDescriptor() ([]byte, []int) {
	return file_careeria_hiring_v1_hiring_proto_rawDescGZIP(), []int{6}
}

type Application struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	Id            string                 `protobuf:"bytes,1,opt,name=id,proto3" json:"id,omitempty"`
	VacancyId     string                 `protobuf:"bytes,2,opt,name=vacancy_id,json=vacancyId,proto3" json:"vacancy_id,omitempty"`
	CandidateId   string                 `protobuf:"bytes,3,opt,name=candidate_id,json=candidateId,proto3" json:"candidate_id,omitempty"`
	CurrentStage  PipelineStage          `protobuf:"varint,4,opt,name=current_stage,json=currentStage,proto3,enum=careeria.hiring.v1.PipelineStage" json:"current_stage,omitempty"`
	Version       int64                  `protobuf:"varint,5,opt,name=version,proto3" json:"version,omitempty"`
	CreatedAt     *timestamppb.Timestamp `protobuf:"bytes,6,opt,name=created_at,json=createdAt,proto3" json:"created_at,omitempty"`
	UpdatedAt     *timestamppb.Timestamp `protobuf:"bytes,7,opt,name=updated_at,json=updatedAt,proto3" json:"updated_at,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *Application) Reset() {
	*x = Application{}
	mi := &file_careeria_hiring_v1_hiring_proto_msgTypes[0]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *Application) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*Application) ProtoMessage() {}

func (x *Application) ProtoReflect() protoreflect.Message {
	mi := &file_careeria_hiring_v1_hiring_proto_msgTypes[0]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*Application) Descriptor() ([]byte, []int) {
	return file_careeria_hiring_v1_hiring_proto_rawDescGZIP(), []int{0}
}

func (x *Application) GetId() string {
	if x != nil {
		return x.Id
	}
	return ""
}

func (x *Application) GetVacancyId() string {
	if x != nil {
		return x.VacancyId
	}
	return ""
}

func (x *Application) GetCandidateId() string {
	if x != nil {
		return x.CandidateId
	}
	return ""
}

func (x *Application) GetCurrentStage() PipelineStage {
	if x != nil {
		return x.CurrentStage
	}
	return PipelineStage_PIPELINE_STAGE_UNSPECIFIED
}

func (x *Application) GetVersion() int64 {
	if x != nil {
		return x.Version
	}
	return 0
}

func (x *Application) GetCreatedAt() *timestamppb.Timestamp {
	if x != nil {
		return x.CreatedAt
	}
	return nil
}

func (x *Application) GetUpdatedAt() *timestamppb.Timestamp {
	if x != nil {
		return x.UpdatedAt
	}
	return nil
}

type StageTransition struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	Id            string                 `protobuf:"bytes,1,opt,name=id,proto3" json:"id,omitempty"`
	FromStage     PipelineStage          `protobuf:"varint,2,opt,name=from_stage,json=fromStage,proto3,enum=careeria.hiring.v1.PipelineStage" json:"from_stage,omitempty"`
	ToStage       PipelineStage          `protobuf:"varint,3,opt,name=to_stage,json=toStage,proto3,enum=careeria.hiring.v1.PipelineStage" json:"to_stage,omitempty"`
	ChangedBy     string                 `protobuf:"bytes,4,opt,name=changed_by,json=changedBy,proto3" json:"changed_by,omitempty"`
	ChangedAt     *timestamppb.Timestamp `protobuf:"bytes,5,opt,name=changed_at,json=changedAt,proto3" json:"changed_at,omitempty"`
	Reason        string                 `protobuf:"bytes,6,opt,name=reason,proto3" json:"reason,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *StageTransition) Reset() {
	*x = StageTransition{}
	mi := &file_careeria_hiring_v1_hiring_proto_msgTypes[1]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *StageTransition) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*StageTransition) ProtoMessage() {}

func (x *StageTransition) ProtoReflect() protoreflect.Message {
	mi := &file_careeria_hiring_v1_hiring_proto_msgTypes[1]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*StageTransition) Descriptor() ([]byte, []int) {
	return file_careeria_hiring_v1_hiring_proto_rawDescGZIP(), []int{1}
}

func (x *StageTransition) GetId() string {
	if x != nil {
		return x.Id
	}
	return ""
}

func (x *StageTransition) GetFromStage() PipelineStage {
	if x != nil {
		return x.FromStage
	}
	return PipelineStage_PIPELINE_STAGE_UNSPECIFIED
}

func (x *StageTransition) GetToStage() PipelineStage {
	if x != nil {
		return x.ToStage
	}
	return PipelineStage_PIPELINE_STAGE_UNSPECIFIED
}

func (x *StageTransition) GetChangedBy() string {
	if x != nil {
		return x.ChangedBy
	}
	return ""
}

func (x *StageTransition) GetChangedAt() *timestamppb.Timestamp {
	if x != nil {
		return x.ChangedAt
	}
	return nil
}

func (x *StageTransition) GetReason() string {
	if x != nil {
		return x.Reason
	}
	return ""
}

type InterviewParticipant struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	IdentityId    string                 `protobuf:"bytes,1,opt,name=identity_id,json=identityId,proto3" json:"identity_id,omitempty"`
	Role          ParticipantRole        `protobuf:"varint,2,opt,name=role,proto3,enum=careeria.hiring.v1.ParticipantRole" json:"role,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *InterviewParticipant) Reset() {
	*x = InterviewParticipant{}
	mi := &file_careeria_hiring_v1_hiring_proto_msgTypes[2]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *InterviewParticipant) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*InterviewParticipant) ProtoMessage() {}

func (x *InterviewParticipant) ProtoReflect() protoreflect.Message {
	mi := &file_careeria_hiring_v1_hiring_proto_msgTypes[2]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*InterviewParticipant) Descriptor() ([]byte, []int) {
	return file_careeria_hiring_v1_hiring_proto_rawDescGZIP(), []int{2}
}

func (x *InterviewParticipant) GetIdentityId() string {
	if x != nil {
		return x.IdentityId
	}
	return ""
}

func (x *InterviewParticipant) GetRole() ParticipantRole {
	if x != nil {
		return x.Role
	}
	return ParticipantRole_PARTICIPANT_ROLE_UNSPECIFIED
}

type InterviewFeedback struct {
	state                 protoimpl.MessageState `protogen:"open.v1"`
	InterviewerIdentityId string                 `protobuf:"bytes,1,opt,name=interviewer_identity_id,json=interviewerIdentityId,proto3" json:"interviewer_identity_id,omitempty"`
	Score                 int32                  `protobuf:"varint,2,opt,name=score,proto3" json:"score,omitempty"`
	Notes                 string                 `protobuf:"bytes,3,opt,name=notes,proto3" json:"notes,omitempty"`
	SubmittedAt           *timestamppb.Timestamp `protobuf:"bytes,4,opt,name=submitted_at,json=submittedAt,proto3" json:"submitted_at,omitempty"`
	unknownFields         protoimpl.UnknownFields
	sizeCache             protoimpl.SizeCache
}

func (x *InterviewFeedback) Reset() {
	*x = InterviewFeedback{}
	mi := &file_careeria_hiring_v1_hiring_proto_msgTypes[3]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *InterviewFeedback) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*InterviewFeedback) ProtoMessage() {}

func (x *InterviewFeedback) ProtoReflect() protoreflect.Message {
	mi := &file_careeria_hiring_v1_hiring_proto_msgTypes[3]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*InterviewFeedback) Descriptor() ([]byte, []int) {
	return file_careeria_hiring_v1_hiring_proto_rawDescGZIP(), []int{3}
}

func (x *InterviewFeedback) GetInterviewerIdentityId() string {
	if x != nil {
		return x.InterviewerIdentityId
	}
	return ""
}

func (x *InterviewFeedback) GetScore() int32 {
	if x != nil {
		return x.Score
	}
	return 0
}

func (x *InterviewFeedback) GetNotes() string {
	if x != nil {
		return x.Notes
	}
	return ""
}

func (x *InterviewFeedback) GetSubmittedAt() *timestamppb.Timestamp {
	if x != nil {
		return x.SubmittedAt
	}
	return nil
}

type Interview struct {
	state            protoimpl.MessageState  `protogen:"open.v1"`
	Id               string                  `protobuf:"bytes,1,opt,name=id,proto3" json:"id,omitempty"`
	ApplicationId    string                  `protobuf:"bytes,2,opt,name=application_id,json=applicationId,proto3" json:"application_id,omitempty"`
	InterviewType    InterviewType           `protobuf:"varint,3,opt,name=interview_type,json=interviewType,proto3,enum=careeria.hiring.v1.InterviewType" json:"interview_type,omitempty"`
	Format           MeetingFormat           `protobuf:"varint,4,opt,name=format,proto3,enum=careeria.hiring.v1.MeetingFormat" json:"format,omitempty"`
	Status           InterviewStatus         `protobuf:"varint,5,opt,name=status,proto3,enum=careeria.hiring.v1.InterviewStatus" json:"status,omitempty"`
	ScheduledStartAt *timestamppb.Timestamp  `protobuf:"bytes,6,opt,name=scheduled_start_at,json=scheduledStartAt,proto3" json:"scheduled_start_at,omitempty"`
	ScheduledEndAt   *timestamppb.Timestamp  `protobuf:"bytes,7,opt,name=scheduled_end_at,json=scheduledEndAt,proto3" json:"scheduled_end_at,omitempty"`
	MeetingRoomUrl   string                  `protobuf:"bytes,8,opt,name=meeting_room_url,json=meetingRoomUrl,proto3" json:"meeting_room_url,omitempty"`
	Participants     []*InterviewParticipant `protobuf:"bytes,9,rep,name=participants,proto3" json:"participants,omitempty"`
	Feedback         []*InterviewFeedback    `protobuf:"bytes,10,rep,name=feedback,proto3" json:"feedback,omitempty"`
	Version          int64                   `protobuf:"varint,11,opt,name=version,proto3" json:"version,omitempty"`
	CreatedAt        *timestamppb.Timestamp  `protobuf:"bytes,12,opt,name=created_at,json=createdAt,proto3" json:"created_at,omitempty"`
	UpdatedAt        *timestamppb.Timestamp  `protobuf:"bytes,13,opt,name=updated_at,json=updatedAt,proto3" json:"updated_at,omitempty"`
	unknownFields    protoimpl.UnknownFields
	sizeCache        protoimpl.SizeCache
}

func (x *Interview) Reset() {
	*x = Interview{}
	mi := &file_careeria_hiring_v1_hiring_proto_msgTypes[4]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *Interview) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*Interview) ProtoMessage() {}

func (x *Interview) ProtoReflect() protoreflect.Message {
	mi := &file_careeria_hiring_v1_hiring_proto_msgTypes[4]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*Interview) Descriptor() ([]byte, []int) {
	return file_careeria_hiring_v1_hiring_proto_rawDescGZIP(), []int{4}
}

func (x *Interview) GetId() string {
	if x != nil {
		return x.Id
	}
	return ""
}

func (x *Interview) GetApplicationId() string {
	if x != nil {
		return x.ApplicationId
	}
	return ""
}

func (x *Interview) GetInterviewType() InterviewType {
	if x != nil {
		return x.InterviewType
	}
	return InterviewType_INTERVIEW_TYPE_UNSPECIFIED
}

func (x *Interview) GetFormat() MeetingFormat {
	if x != nil {
		return x.Format
	}
	return MeetingFormat_MEETING_FORMAT_UNSPECIFIED
}

func (x *Interview) GetStatus() InterviewStatus {
	if x != nil {
		return x.Status
	}
	return InterviewStatus_INTERVIEW_STATUS_UNSPECIFIED
}

func (x *Interview) GetScheduledStartAt() *timestamppb.Timestamp {
	if x != nil {
		return x.ScheduledStartAt
	}
	return nil
}

func (x *Interview) GetScheduledEndAt() *timestamppb.Timestamp {
	if x != nil {
		return x.ScheduledEndAt
	}
	return nil
}

func (x *Interview) GetMeetingRoomUrl() string {
	if x != nil {
		return x.MeetingRoomUrl
	}
	return ""
}

func (x *Interview) GetParticipants() []*InterviewParticipant {
	if x != nil {
		return x.Participants
	}
	return nil
}

func (x *Interview) GetFeedback() []*InterviewFeedback {
	if x != nil {
		return x.Feedback
	}
	return nil
}

func (x *Interview) GetVersion() int64 {
	if x != nil {
		return x.Version
	}
	return 0
}

func (x *Interview) GetCreatedAt() *timestamppb.Timestamp {
	if x != nil {
		return x.CreatedAt
	}
	return nil
}

func (x *Interview) GetUpdatedAt() *timestamppb.Timestamp {
	if x != nil {
		return x.UpdatedAt
	}
	return nil
}

type Offer struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	Id            string                 `protobuf:"bytes,1,opt,name=id,proto3" json:"id,omitempty"`
	ApplicationId string                 `protobuf:"bytes,2,opt,name=application_id,json=applicationId,proto3" json:"application_id,omitempty"`
	Compensation  int64                  `protobuf:"varint,3,opt,name=compensation,proto3" json:"compensation,omitempty"`
	Currency      string                 `protobuf:"bytes,4,opt,name=currency,proto3" json:"currency,omitempty"`
	Grade         string                 `protobuf:"bytes,5,opt,name=grade,proto3" json:"grade,omitempty"`
	Status        OfferStatus            `protobuf:"varint,6,opt,name=status,proto3,enum=careeria.hiring.v1.OfferStatus" json:"status,omitempty"`
	ExpiresAt     *timestamppb.Timestamp `protobuf:"bytes,7,opt,name=expires_at,json=expiresAt,proto3" json:"expires_at,omitempty"`
	Version       int64                  `protobuf:"varint,8,opt,name=version,proto3" json:"version,omitempty"`
	CreatedAt     *timestamppb.Timestamp `protobuf:"bytes,9,opt,name=created_at,json=createdAt,proto3" json:"created_at,omitempty"`
	UpdatedAt     *timestamppb.Timestamp `protobuf:"bytes,10,opt,name=updated_at,json=updatedAt,proto3" json:"updated_at,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *Offer) Reset() {
	*x = Offer{}
	mi := &file_careeria_hiring_v1_hiring_proto_msgTypes[5]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *Offer) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*Offer) ProtoMessage() {}

func (x *Offer) ProtoReflect() protoreflect.Message {
	mi := &file_careeria_hiring_v1_hiring_proto_msgTypes[5]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*Offer) Descriptor() ([]byte, []int) {
	return file_careeria_hiring_v1_hiring_proto_rawDescGZIP(), []int{5}
}

func (x *Offer) GetId() string {
	if x != nil {
		return x.Id
	}
	return ""
}

func (x *Offer) GetApplicationId() string {
	if x != nil {
		return x.ApplicationId
	}
	return ""
}

func (x *Offer) GetCompensation() int64 {
	if x != nil {
		return x.Compensation
	}
	return 0
}

func (x *Offer) GetCurrency() string {
	if x != nil {
		return x.Currency
	}
	return ""
}

func (x *Offer) GetGrade() string {
	if x != nil {
		return x.Grade
	}
	return ""
}

func (x *Offer) GetStatus() OfferStatus {
	if x != nil {
		return x.Status
	}
	return OfferStatus_OFFER_STATUS_UNSPECIFIED
}

func (x *Offer) GetExpiresAt() *timestamppb.Timestamp {
	if x != nil {
		return x.ExpiresAt
	}
	return nil
}

func (x *Offer) GetVersion() int64 {
	if x != nil {
		return x.Version
	}
	return 0
}

func (x *Offer) GetCreatedAt() *timestamppb.Timestamp {
	if x != nil {
		return x.CreatedAt
	}
	return nil
}

func (x *Offer) GetUpdatedAt() *timestamppb.Timestamp {
	if x != nil {
		return x.UpdatedAt
	}
	return nil
}

var File_careeria_hiring_v1_hiring_proto protoreflect.FileDescriptor

const file_careeria_hiring_v1_hiring_proto_rawDesc = "" +
	"\n" +
	"\x1fcareeria/hiring/v1/hiring.proto\x12\x12careeria.hiring.v1\x1a\x1fgoogle/protobuf/timestamp.proto\"\xb7\x02\n" +
	"\vApplication\x12\x0e\n" +
	"\x02id\x18\x01 \x01(\tR\x02id\x12\x1d\n" +
	"\n" +
	"vacancy_id\x18\x02 \x01(\tR\tvacancyId\x12!\n" +
	"\fcandidate_id\x18\x03 \x01(\tR\vcandidateId\x12F\n" +
	"\rcurrent_stage\x18\x04 \x01(\x0e2!.careeria.hiring.v1.PipelineStageR\fcurrentStage\x12\x18\n" +
	"\aversion\x18\x05 \x01(\x03R\aversion\x129\n" +
	"\n" +
	"created_at\x18\x06 \x01(\v2\x1a.google.protobuf.TimestampR\tcreatedAt\x129\n" +
	"\n" +
	"updated_at\x18\a \x01(\v2\x1a.google.protobuf.TimestampR\tupdatedAt\"\x93\x02\n" +
	"\x0fStageTransition\x12\x0e\n" +
	"\x02id\x18\x01 \x01(\tR\x02id\x12@\n" +
	"\n" +
	"from_stage\x18\x02 \x01(\x0e2!.careeria.hiring.v1.PipelineStageR\tfromStage\x12<\n" +
	"\bto_stage\x18\x03 \x01(\x0e2!.careeria.hiring.v1.PipelineStageR\atoStage\x12\x1d\n" +
	"\n" +
	"changed_by\x18\x04 \x01(\tR\tchangedBy\x129\n" +
	"\n" +
	"changed_at\x18\x05 \x01(\v2\x1a.google.protobuf.TimestampR\tchangedAt\x12\x16\n" +
	"\x06reason\x18\x06 \x01(\tR\x06reason\"p\n" +
	"\x14InterviewParticipant\x12\x1f\n" +
	"\videntity_id\x18\x01 \x01(\tR\n" +
	"identityId\x127\n" +
	"\x04role\x18\x02 \x01(\x0e2#.careeria.hiring.v1.ParticipantRoleR\x04role\"\xb6\x01\n" +
	"\x11InterviewFeedback\x126\n" +
	"\x17interviewer_identity_id\x18\x01 \x01(\tR\x15interviewerIdentityId\x12\x14\n" +
	"\x05score\x18\x02 \x01(\x05R\x05score\x12\x14\n" +
	"\x05notes\x18\x03 \x01(\tR\x05notes\x12=\n" +
	"\fsubmitted_at\x18\x04 \x01(\v2\x1a.google.protobuf.TimestampR\vsubmittedAt\"\xdf\x05\n" +
	"\tInterview\x12\x0e\n" +
	"\x02id\x18\x01 \x01(\tR\x02id\x12%\n" +
	"\x0eapplication_id\x18\x02 \x01(\tR\rapplicationId\x12H\n" +
	"\x0einterview_type\x18\x03 \x01(\x0e2!.careeria.hiring.v1.InterviewTypeR\rinterviewType\x129\n" +
	"\x06format\x18\x04 \x01(\x0e2!.careeria.hiring.v1.MeetingFormatR\x06format\x12;\n" +
	"\x06status\x18\x05 \x01(\x0e2#.careeria.hiring.v1.InterviewStatusR\x06status\x12H\n" +
	"\x12scheduled_start_at\x18\x06 \x01(\v2\x1a.google.protobuf.TimestampR\x10scheduledStartAt\x12D\n" +
	"\x10scheduled_end_at\x18\a \x01(\v2\x1a.google.protobuf.TimestampR\x0escheduledEndAt\x12(\n" +
	"\x10meeting_room_url\x18\b \x01(\tR\x0emeetingRoomUrl\x12L\n" +
	"\fparticipants\x18\t \x03(\v2(.careeria.hiring.v1.InterviewParticipantR\fparticipants\x12A\n" +
	"\bfeedback\x18\n" +
	" \x03(\v2%.careeria.hiring.v1.InterviewFeedbackR\bfeedback\x12\x18\n" +
	"\aversion\x18\v \x01(\x03R\aversion\x129\n" +
	"\n" +
	"created_at\x18\f \x01(\v2\x1a.google.protobuf.TimestampR\tcreatedAt\x129\n" +
	"\n" +
	"updated_at\x18\r \x01(\v2\x1a.google.protobuf.TimestampR\tupdatedAt\"\x98\x03\n" +
	"\x05Offer\x12\x0e\n" +
	"\x02id\x18\x01 \x01(\tR\x02id\x12%\n" +
	"\x0eapplication_id\x18\x02 \x01(\tR\rapplicationId\x12\"\n" +
	"\fcompensation\x18\x03 \x01(\x03R\fcompensation\x12\x1a\n" +
	"\bcurrency\x18\x04 \x01(\tR\bcurrency\x12\x14\n" +
	"\x05grade\x18\x05 \x01(\tR\x05grade\x127\n" +
	"\x06status\x18\x06 \x01(\x0e2\x1f.careeria.hiring.v1.OfferStatusR\x06status\x129\n" +
	"\n" +
	"expires_at\x18\a \x01(\v2\x1a.google.protobuf.TimestampR\texpiresAt\x12\x18\n" +
	"\aversion\x18\b \x01(\x03R\aversion\x129\n" +
	"\n" +
	"created_at\x18\t \x01(\v2\x1a.google.protobuf.TimestampR\tcreatedAt\x129\n" +
	"\n" +
	"updated_at\x18\n" +
	" \x01(\v2\x1a.google.protobuf.TimestampR\tupdatedAt*\xc5\x02\n" +
	"\rPipelineStage\x12\x1e\n" +
	"\x1aPIPELINE_STAGE_UNSPECIFIED\x10\x00\x12\x1a\n" +
	"\x16PIPELINE_STAGE_APPLIED\x10\x01\x12\x1c\n" +
	"\x18PIPELINE_STAGE_SCREENING\x10\x02\x12\"\n" +
	"\x1ePIPELINE_STAGE_TECH_ASSESSMENT\x10\x03\x12\x1c\n" +
	"\x18PIPELINE_STAGE_INTERVIEW\x10\x04\x12 \n" +
	"\x1cPIPELINE_STAGE_OFFER_PENDING\x10\x05\x12!\n" +
	"\x1dPIPELINE_STAGE_OFFER_ACCEPTED\x10\x06\x12\x18\n" +
	"\x14PIPELINE_STAGE_HIRED\x10\a\x12\x1b\n" +
	"\x17PIPELINE_STAGE_REJECTED\x10\b\x12\x1c\n" +
	"\x18PIPELINE_STAGE_WITHDRAWN\x10\t*\x93\x01\n" +
	"\x0fInterviewStatus\x12 \n" +
	"\x1cINTERVIEW_STATUS_UNSPECIFIED\x10\x00\x12\x1e\n" +
	"\x1aINTERVIEW_STATUS_SCHEDULED\x10\x01\x12\x1e\n" +
	"\x1aINTERVIEW_STATUS_COMPLETED\x10\x02\x12\x1e\n" +
	"\x1aINTERVIEW_STATUS_CANCELLED\x10\x03*\xe9\x01\n" +
	"\rInterviewType\x12\x1e\n" +
	"\x1aINTERVIEW_TYPE_UNSPECIFIED\x10\x00\x12\x1c\n" +
	"\x18INTERVIEW_TYPE_SCREENING\x10\x01\x12\x1c\n" +
	"\x18INTERVIEW_TYPE_TECHNICAL\x10\x02\x12 \n" +
	"\x1cINTERVIEW_TYPE_SYSTEM_DESIGN\x10\x03\x12\x1d\n" +
	"\x19INTERVIEW_TYPE_BEHAVIORAL\x10\x04\x12\x1d\n" +
	"\x19INTERVIEW_TYPE_BAR_RAISER\x10\x05\x12\x1c\n" +
	"\x18INTERVIEW_TYPE_EXECUTIVE\x10\x06*\x8f\x01\n" +
	"\rMeetingFormat\x12\x1e\n" +
	"\x1aMEETING_FORMAT_UNSPECIFIED\x10\x00\x12!\n" +
	"\x1dMEETING_FORMAT_ONLINE_LIVEKIT\x10\x01\x12\x19\n" +
	"\x15MEETING_FORMAT_ONSITE\x10\x02\x12 \n" +
	"\x1cMEETING_FORMAT_EXTERNAL_LINK\x10\x03*\xa1\x02\n" +
	"\x0fParticipantRole\x12 \n" +
	"\x1cPARTICIPANT_ROLE_UNSPECIFIED\x10\x00\x12%\n" +
	"!PARTICIPANT_ROLE_LEAD_INTERVIEWER\x10\x01\x12 \n" +
	"\x1cPARTICIPANT_ROLE_INTERVIEWER\x10\x02\x12#\n" +
	"\x1fPARTICIPANT_ROLE_HIRING_MANAGER\x10\x03\x12\x1e\n" +
	"\x1aPARTICIPANT_ROLE_RECRUITER\x10\x04\x12\x1f\n" +
	"\x1bPARTICIPANT_ROLE_BAR_RAISER\x10\x05\x12\x1d\n" +
	"\x19PARTICIPANT_ROLE_OBSERVER\x10\x06\x12\x1e\n" +
	"\x1aPARTICIPANT_ROLE_CANDIDATE\x10\a*\xc4\x01\n" +
	"\vOfferStatus\x12\x1c\n" +
	"\x18OFFER_STATUS_UNSPECIFIED\x10\x00\x12\x16\n" +
	"\x12OFFER_STATUS_DRAFT\x10\x01\x12\x15\n" +
	"\x11OFFER_STATUS_SENT\x10\x02\x12\x19\n" +
	"\x15OFFER_STATUS_ACCEPTED\x10\x03\x12\x19\n" +
	"\x15OFFER_STATUS_DECLINED\x10\x04\x12\x18\n" +
	"\x14OFFER_STATUS_EXPIRED\x10\x05\x12\x18\n" +
	"\x14OFFER_STATUS_REVOKED\x10\x06*\x87\x02\n" +
	"\n" +
	"RejectCode\x12\x1b\n" +
	"\x17REJECT_CODE_UNSPECIFIED\x10\x00\x12\x1d\n" +
	"\x19REJECT_CODE_NOT_QUALIFIED\x10\x01\x12!\n" +
	"\x1dREJECT_CODE_ASSESSMENT_FAILED\x10\x02\x12 \n" +
	"\x1cREJECT_CODE_CULTURE_MISMATCH\x10\x03\x12\"\n" +
	"\x1eREJECT_CODE_CANDIDATE_WITHDREW\x10\x04\x12\x1e\n" +
	"\x1aREJECT_CODE_VACANCY_CLOSED\x10\x05\x12\x1d\n" +
	"\x19REJECT_CODE_OVERQUALIFIED\x10\x06\x12\x15\n" +
	"\x11REJECT_CODE_OTHER\x10\aBHZFgithub.com/krackl1n/careeria/contracts/gen/careeria/hiring/v1;hiringv1b\x06proto3"

var (
	file_careeria_hiring_v1_hiring_proto_rawDescOnce sync.Once
	file_careeria_hiring_v1_hiring_proto_rawDescData []byte
)

func file_careeria_hiring_v1_hiring_proto_rawDescGZIP() []byte {
	file_careeria_hiring_v1_hiring_proto_rawDescOnce.Do(func() {
		file_careeria_hiring_v1_hiring_proto_rawDescData = protoimpl.X.CompressGZIP(unsafe.Slice(unsafe.StringData(file_careeria_hiring_v1_hiring_proto_rawDesc), len(file_careeria_hiring_v1_hiring_proto_rawDesc)))
	})
	return file_careeria_hiring_v1_hiring_proto_rawDescData
}

var file_careeria_hiring_v1_hiring_proto_enumTypes = make([]protoimpl.EnumInfo, 7)
var file_careeria_hiring_v1_hiring_proto_msgTypes = make([]protoimpl.MessageInfo, 6)
var file_careeria_hiring_v1_hiring_proto_goTypes = []any{
	(PipelineStage)(0),
	(InterviewStatus)(0),
	(InterviewType)(0),
	(MeetingFormat)(0),
	(ParticipantRole)(0),
	(OfferStatus)(0),
	(RejectCode)(0),
	(*Application)(nil),
	(*StageTransition)(nil),
	(*InterviewParticipant)(nil),
	(*InterviewFeedback)(nil),
	(*Interview)(nil),
	(*Offer)(nil),
	(*timestamppb.Timestamp)(nil),
}
var file_careeria_hiring_v1_hiring_proto_depIdxs = []int32{
	0,
	13,
	13,
	0,
	0,
	13,
	4,
	13,
	2,
	3,
	1,
	13,
	13,
	9,
	10,
	13,
	13,
	5,
	13,
	13,
	13,
	21,
	21,
	21,
	21,
	0,
}

func init() { file_careeria_hiring_v1_hiring_proto_init() }
func file_careeria_hiring_v1_hiring_proto_init() {
	if File_careeria_hiring_v1_hiring_proto != nil {
		return
	}
	type x struct{}
	out := protoimpl.TypeBuilder{
		File: protoimpl.DescBuilder{
			GoPackagePath: reflect.TypeOf(x{}).PkgPath(),
			RawDescriptor: unsafe.Slice(unsafe.StringData(file_careeria_hiring_v1_hiring_proto_rawDesc), len(file_careeria_hiring_v1_hiring_proto_rawDesc)),
			NumEnums:      7,
			NumMessages:   6,
			NumExtensions: 0,
			NumServices:   0,
		},
		GoTypes:           file_careeria_hiring_v1_hiring_proto_goTypes,
		DependencyIndexes: file_careeria_hiring_v1_hiring_proto_depIdxs,
		EnumInfos:         file_careeria_hiring_v1_hiring_proto_enumTypes,
		MessageInfos:      file_careeria_hiring_v1_hiring_proto_msgTypes,
	}.Build()
	File_careeria_hiring_v1_hiring_proto = out.File
	file_careeria_hiring_v1_hiring_proto_goTypes = nil
	file_careeria_hiring_v1_hiring_proto_depIdxs = nil
}
