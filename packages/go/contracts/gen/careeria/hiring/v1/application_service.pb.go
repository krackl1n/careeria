// Code generated. DO NOT EDIT.

package hiringv1

import (
	_ "github.com/envoyproxy/protoc-gen-validate/validate"
	_ "github.com/grpc-ecosystem/grpc-gateway/v2/protoc-gen-openapiv2/options"
	_ "github.com/krackl1n/careeria/contracts/gen/authentication/policy/v1"
	_ "google.golang.org/genproto/googleapis/api/annotations"
	protoreflect "google.golang.org/protobuf/reflect/protoreflect"
	protoimpl "google.golang.org/protobuf/runtime/protoimpl"
	reflect "reflect"
	sync "sync"
	unsafe "unsafe"
)

const (
	_ = protoimpl.EnforceVersion(20 - protoimpl.MinVersion)

	_ = protoimpl.EnforceVersion(protoimpl.MaxVersion - 20)
)

type ApplyVacancyRequest struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	VacancyId     string                 `protobuf:"bytes,1,opt,name=vacancy_id,json=vacancyId,proto3" json:"vacancy_id,omitempty"`
	CandidateId   string                 `protobuf:"bytes,2,opt,name=candidate_id,json=candidateId,proto3" json:"candidate_id,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *ApplyVacancyRequest) Reset() {
	*x = ApplyVacancyRequest{}
	mi := &file_careeria_hiring_v1_application_service_proto_msgTypes[0]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *ApplyVacancyRequest) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*ApplyVacancyRequest) ProtoMessage() {}

func (x *ApplyVacancyRequest) ProtoReflect() protoreflect.Message {
	mi := &file_careeria_hiring_v1_application_service_proto_msgTypes[0]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*ApplyVacancyRequest) Descriptor() ([]byte, []int) {
	return file_careeria_hiring_v1_application_service_proto_rawDescGZIP(), []int{0}
}

func (x *ApplyVacancyRequest) GetVacancyId() string {
	if x != nil {
		return x.VacancyId
	}
	return ""
}

func (x *ApplyVacancyRequest) GetCandidateId() string {
	if x != nil {
		return x.CandidateId
	}
	return ""
}

type ApplyVacancyResponse struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	ApplicationId string                 `protobuf:"bytes,1,opt,name=application_id,json=applicationId,proto3" json:"application_id,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *ApplyVacancyResponse) Reset() {
	*x = ApplyVacancyResponse{}
	mi := &file_careeria_hiring_v1_application_service_proto_msgTypes[1]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *ApplyVacancyResponse) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*ApplyVacancyResponse) ProtoMessage() {}

func (x *ApplyVacancyResponse) ProtoReflect() protoreflect.Message {
	mi := &file_careeria_hiring_v1_application_service_proto_msgTypes[1]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*ApplyVacancyResponse) Descriptor() ([]byte, []int) {
	return file_careeria_hiring_v1_application_service_proto_rawDescGZIP(), []int{1}
}

func (x *ApplyVacancyResponse) GetApplicationId() string {
	if x != nil {
		return x.ApplicationId
	}
	return ""
}

type ChangeStageRequest struct {
	state           protoimpl.MessageState `protogen:"open.v1"`
	ApplicationId   string                 `protobuf:"bytes,1,opt,name=application_id,json=applicationId,proto3" json:"application_id,omitempty"`
	ExpectedVersion int64                  `protobuf:"varint,2,opt,name=expected_version,json=expectedVersion,proto3" json:"expected_version,omitempty"`
	Stage           PipelineStage          `protobuf:"varint,3,opt,name=stage,proto3,enum=careeria.hiring.v1.PipelineStage" json:"stage,omitempty"`
	Reason          string                 `protobuf:"bytes,4,opt,name=reason,proto3" json:"reason,omitempty"`
	unknownFields   protoimpl.UnknownFields
	sizeCache       protoimpl.SizeCache
}

func (x *ChangeStageRequest) Reset() {
	*x = ChangeStageRequest{}
	mi := &file_careeria_hiring_v1_application_service_proto_msgTypes[2]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *ChangeStageRequest) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*ChangeStageRequest) ProtoMessage() {}

func (x *ChangeStageRequest) ProtoReflect() protoreflect.Message {
	mi := &file_careeria_hiring_v1_application_service_proto_msgTypes[2]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*ChangeStageRequest) Descriptor() ([]byte, []int) {
	return file_careeria_hiring_v1_application_service_proto_rawDescGZIP(), []int{2}
}

func (x *ChangeStageRequest) GetApplicationId() string {
	if x != nil {
		return x.ApplicationId
	}
	return ""
}

func (x *ChangeStageRequest) GetExpectedVersion() int64 {
	if x != nil {
		return x.ExpectedVersion
	}
	return 0
}

func (x *ChangeStageRequest) GetStage() PipelineStage {
	if x != nil {
		return x.Stage
	}
	return PipelineStage_PIPELINE_STAGE_UNSPECIFIED
}

func (x *ChangeStageRequest) GetReason() string {
	if x != nil {
		return x.Reason
	}
	return ""
}

type ChangeStageResponse struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *ChangeStageResponse) Reset() {
	*x = ChangeStageResponse{}
	mi := &file_careeria_hiring_v1_application_service_proto_msgTypes[3]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *ChangeStageResponse) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*ChangeStageResponse) ProtoMessage() {}

func (x *ChangeStageResponse) ProtoReflect() protoreflect.Message {
	mi := &file_careeria_hiring_v1_application_service_proto_msgTypes[3]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*ChangeStageResponse) Descriptor() ([]byte, []int) {
	return file_careeria_hiring_v1_application_service_proto_rawDescGZIP(), []int{3}
}

type RejectApplicationRequest struct {
	state           protoimpl.MessageState `protogen:"open.v1"`
	ApplicationId   string                 `protobuf:"bytes,1,opt,name=application_id,json=applicationId,proto3" json:"application_id,omitempty"`
	ExpectedVersion int64                  `protobuf:"varint,2,opt,name=expected_version,json=expectedVersion,proto3" json:"expected_version,omitempty"`
	Code            RejectCode             `protobuf:"varint,3,opt,name=code,proto3,enum=careeria.hiring.v1.RejectCode" json:"code,omitempty"`
	Comment         string                 `protobuf:"bytes,4,opt,name=comment,proto3" json:"comment,omitempty"`
	unknownFields   protoimpl.UnknownFields
	sizeCache       protoimpl.SizeCache
}

func (x *RejectApplicationRequest) Reset() {
	*x = RejectApplicationRequest{}
	mi := &file_careeria_hiring_v1_application_service_proto_msgTypes[4]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *RejectApplicationRequest) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*RejectApplicationRequest) ProtoMessage() {}

func (x *RejectApplicationRequest) ProtoReflect() protoreflect.Message {
	mi := &file_careeria_hiring_v1_application_service_proto_msgTypes[4]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*RejectApplicationRequest) Descriptor() ([]byte, []int) {
	return file_careeria_hiring_v1_application_service_proto_rawDescGZIP(), []int{4}
}

func (x *RejectApplicationRequest) GetApplicationId() string {
	if x != nil {
		return x.ApplicationId
	}
	return ""
}

func (x *RejectApplicationRequest) GetExpectedVersion() int64 {
	if x != nil {
		return x.ExpectedVersion
	}
	return 0
}

func (x *RejectApplicationRequest) GetCode() RejectCode {
	if x != nil {
		return x.Code
	}
	return RejectCode_REJECT_CODE_UNSPECIFIED
}

func (x *RejectApplicationRequest) GetComment() string {
	if x != nil {
		return x.Comment
	}
	return ""
}

type RejectApplicationResponse struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *RejectApplicationResponse) Reset() {
	*x = RejectApplicationResponse{}
	mi := &file_careeria_hiring_v1_application_service_proto_msgTypes[5]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *RejectApplicationResponse) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*RejectApplicationResponse) ProtoMessage() {}

func (x *RejectApplicationResponse) ProtoReflect() protoreflect.Message {
	mi := &file_careeria_hiring_v1_application_service_proto_msgTypes[5]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*RejectApplicationResponse) Descriptor() ([]byte, []int) {
	return file_careeria_hiring_v1_application_service_proto_rawDescGZIP(), []int{5}
}

type WithdrawApplicationRequest struct {
	state           protoimpl.MessageState `protogen:"open.v1"`
	ApplicationId   string                 `protobuf:"bytes,1,opt,name=application_id,json=applicationId,proto3" json:"application_id,omitempty"`
	ExpectedVersion int64                  `protobuf:"varint,2,opt,name=expected_version,json=expectedVersion,proto3" json:"expected_version,omitempty"`
	Reason          string                 `protobuf:"bytes,3,opt,name=reason,proto3" json:"reason,omitempty"`
	unknownFields   protoimpl.UnknownFields
	sizeCache       protoimpl.SizeCache
}

func (x *WithdrawApplicationRequest) Reset() {
	*x = WithdrawApplicationRequest{}
	mi := &file_careeria_hiring_v1_application_service_proto_msgTypes[6]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *WithdrawApplicationRequest) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*WithdrawApplicationRequest) ProtoMessage() {}

func (x *WithdrawApplicationRequest) ProtoReflect() protoreflect.Message {
	mi := &file_careeria_hiring_v1_application_service_proto_msgTypes[6]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*WithdrawApplicationRequest) Descriptor() ([]byte, []int) {
	return file_careeria_hiring_v1_application_service_proto_rawDescGZIP(), []int{6}
}

func (x *WithdrawApplicationRequest) GetApplicationId() string {
	if x != nil {
		return x.ApplicationId
	}
	return ""
}

func (x *WithdrawApplicationRequest) GetExpectedVersion() int64 {
	if x != nil {
		return x.ExpectedVersion
	}
	return 0
}

func (x *WithdrawApplicationRequest) GetReason() string {
	if x != nil {
		return x.Reason
	}
	return ""
}

type WithdrawApplicationResponse struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *WithdrawApplicationResponse) Reset() {
	*x = WithdrawApplicationResponse{}
	mi := &file_careeria_hiring_v1_application_service_proto_msgTypes[7]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *WithdrawApplicationResponse) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*WithdrawApplicationResponse) ProtoMessage() {}

func (x *WithdrawApplicationResponse) ProtoReflect() protoreflect.Message {
	mi := &file_careeria_hiring_v1_application_service_proto_msgTypes[7]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*WithdrawApplicationResponse) Descriptor() ([]byte, []int) {
	return file_careeria_hiring_v1_application_service_proto_rawDescGZIP(), []int{7}
}

type GetApplicationRequest struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	ApplicationId string                 `protobuf:"bytes,1,opt,name=application_id,json=applicationId,proto3" json:"application_id,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *GetApplicationRequest) Reset() {
	*x = GetApplicationRequest{}
	mi := &file_careeria_hiring_v1_application_service_proto_msgTypes[8]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *GetApplicationRequest) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*GetApplicationRequest) ProtoMessage() {}

func (x *GetApplicationRequest) ProtoReflect() protoreflect.Message {
	mi := &file_careeria_hiring_v1_application_service_proto_msgTypes[8]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*GetApplicationRequest) Descriptor() ([]byte, []int) {
	return file_careeria_hiring_v1_application_service_proto_rawDescGZIP(), []int{8}
}

func (x *GetApplicationRequest) GetApplicationId() string {
	if x != nil {
		return x.ApplicationId
	}
	return ""
}

type GetApplicationResponse struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	Application   *Application           `protobuf:"bytes,1,opt,name=application,proto3" json:"application,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *GetApplicationResponse) Reset() {
	*x = GetApplicationResponse{}
	mi := &file_careeria_hiring_v1_application_service_proto_msgTypes[9]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *GetApplicationResponse) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*GetApplicationResponse) ProtoMessage() {}

func (x *GetApplicationResponse) ProtoReflect() protoreflect.Message {
	mi := &file_careeria_hiring_v1_application_service_proto_msgTypes[9]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*GetApplicationResponse) Descriptor() ([]byte, []int) {
	return file_careeria_hiring_v1_application_service_proto_rawDescGZIP(), []int{9}
}

func (x *GetApplicationResponse) GetApplication() *Application {
	if x != nil {
		return x.Application
	}
	return nil
}

type GetPipelineHistoryRequest struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	ApplicationId string                 `protobuf:"bytes,1,opt,name=application_id,json=applicationId,proto3" json:"application_id,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *GetPipelineHistoryRequest) Reset() {
	*x = GetPipelineHistoryRequest{}
	mi := &file_careeria_hiring_v1_application_service_proto_msgTypes[10]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *GetPipelineHistoryRequest) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*GetPipelineHistoryRequest) ProtoMessage() {}

func (x *GetPipelineHistoryRequest) ProtoReflect() protoreflect.Message {
	mi := &file_careeria_hiring_v1_application_service_proto_msgTypes[10]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*GetPipelineHistoryRequest) Descriptor() ([]byte, []int) {
	return file_careeria_hiring_v1_application_service_proto_rawDescGZIP(), []int{10}
}

func (x *GetPipelineHistoryRequest) GetApplicationId() string {
	if x != nil {
		return x.ApplicationId
	}
	return ""
}

type GetPipelineHistoryResponse struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	Application   *Application           `protobuf:"bytes,1,opt,name=application,proto3" json:"application,omitempty"`
	Transitions   []*StageTransition     `protobuf:"bytes,2,rep,name=transitions,proto3" json:"transitions,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *GetPipelineHistoryResponse) Reset() {
	*x = GetPipelineHistoryResponse{}
	mi := &file_careeria_hiring_v1_application_service_proto_msgTypes[11]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *GetPipelineHistoryResponse) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*GetPipelineHistoryResponse) ProtoMessage() {}

func (x *GetPipelineHistoryResponse) ProtoReflect() protoreflect.Message {
	mi := &file_careeria_hiring_v1_application_service_proto_msgTypes[11]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*GetPipelineHistoryResponse) Descriptor() ([]byte, []int) {
	return file_careeria_hiring_v1_application_service_proto_rawDescGZIP(), []int{11}
}

func (x *GetPipelineHistoryResponse) GetApplication() *Application {
	if x != nil {
		return x.Application
	}
	return nil
}

func (x *GetPipelineHistoryResponse) GetTransitions() []*StageTransition {
	if x != nil {
		return x.Transitions
	}
	return nil
}

var File_careeria_hiring_v1_application_service_proto protoreflect.FileDescriptor

const file_careeria_hiring_v1_application_service_proto_rawDesc = "" +
	"\n" +
	",careeria/hiring/v1/application_service.proto\x12\x12careeria.hiring.v1\x1a%authentication/policy/v1/policy.proto\x1a\x1fcareeria/hiring/v1/hiring.proto\x1a\x1cgoogle/api/annotations.proto\x1a\x1fgoogle/api/field_behavior.proto\x1a.protoc-gen-openapiv2/options/annotations.proto\x1a\x17validate/validate.proto\"q\n" +
	"\x13ApplyVacancyRequest\x12*\n" +
	"\n" +
	"vacancy_id\x18\x01 \x01(\tB\v\xe0A\x02\xfaB\x05r\x03\xb0\x01\x01R\tvacancyId\x12.\n" +
	"\fcandidate_id\x18\x02 \x01(\tB\v\xe0A\x02\xfaB\x05r\x03\xb0\x01\x01R\vcandidateId\"=\n" +
	"\x14ApplyVacancyResponse\x12%\n" +
	"\x0eapplication_id\x18\x01 \x01(\tR\rapplicationId\"\xdf\x01\n" +
	"\x12ChangeStageRequest\x122\n" +
	"\x0eapplication_id\x18\x01 \x01(\tB\v\xe0A\x02\xfaB\x05r\x03\xb0\x01\x01R\rapplicationId\x125\n" +
	"\x10expected_version\x18\x02 \x01(\x03B\n" +
	"\xe0A\x02\xfaB\x04\"\x02 \x00R\x0fexpectedVersion\x12F\n" +
	"\x05stage\x18\x03 \x01(\x0e2!.careeria.hiring.v1.PipelineStageB\r\xe0A\x02\xfaB\a\x82\x01\x04\x10\x01 \x00R\x05stage\x12\x16\n" +
	"\x06reason\x18\x04 \x01(\tR\x06reason\"\x15\n" +
	"\x13ChangeStageResponse\"\xe2\x01\n" +
	"\x18RejectApplicationRequest\x122\n" +
	"\x0eapplication_id\x18\x01 \x01(\tB\v\xe0A\x02\xfaB\x05r\x03\xb0\x01\x01R\rapplicationId\x125\n" +
	"\x10expected_version\x18\x02 \x01(\x03B\n" +
	"\xe0A\x02\xfaB\x04\"\x02 \x00R\x0fexpectedVersion\x12A\n" +
	"\x04code\x18\x03 \x01(\x0e2\x1e.careeria.hiring.v1.RejectCodeB\r\xe0A\x02\xfaB\a\x82\x01\x04\x10\x01 \x00R\x04code\x12\x18\n" +
	"\acomment\x18\x04 \x01(\tR\acomment\"\x1b\n" +
	"\x19RejectApplicationResponse\"\x9f\x01\n" +
	"\x1aWithdrawApplicationRequest\x122\n" +
	"\x0eapplication_id\x18\x01 \x01(\tB\v\xe0A\x02\xfaB\x05r\x03\xb0\x01\x01R\rapplicationId\x125\n" +
	"\x10expected_version\x18\x02 \x01(\x03B\n" +
	"\xe0A\x02\xfaB\x04\"\x02 \x00R\x0fexpectedVersion\x12\x16\n" +
	"\x06reason\x18\x03 \x01(\tR\x06reason\"\x1d\n" +
	"\x1bWithdrawApplicationResponse\"K\n" +
	"\x15GetApplicationRequest\x122\n" +
	"\x0eapplication_id\x18\x01 \x01(\tB\v\xe0A\x02\xfaB\x05r\x03\xb0\x01\x01R\rapplicationId\"[\n" +
	"\x16GetApplicationResponse\x12A\n" +
	"\vapplication\x18\x01 \x01(\v2\x1f.careeria.hiring.v1.ApplicationR\vapplication\"O\n" +
	"\x19GetPipelineHistoryRequest\x122\n" +
	"\x0eapplication_id\x18\x01 \x01(\tB\v\xe0A\x02\xfaB\x05r\x03\xb0\x01\x01R\rapplicationId\"\xa6\x01\n" +
	"\x1aGetPipelineHistoryResponse\x12A\n" +
	"\vapplication\x18\x01 \x01(\v2\x1f.careeria.hiring.v1.ApplicationR\vapplication\x12E\n" +
	"\vtransitions\x18\x02 \x03(\v2#.careeria.hiring.v1.StageTransitionR\vtransitions2\x96\x10\n" +
	"\x12ApplicationService\x12\xaf\x02\n" +
	"\fApplyVacancy\x12'.careeria.hiring.v1.ApplyVacancyRequest\x1a(.careeria.hiring.v1.ApplyVacancyResponse\"\xcb\x01\x92A\x9d\x01\n" +
	"\x12Hiring Application\x12\x1bСоздать отклик\x1aVСоздаёт активный отклик кандидата на вакансию.*\x12HiringApplyVacancy\x88\xb5\x18\x01\x82\xd3\xe4\x93\x02 :\x01*\"\x1b/api/v1/hiring/applications\x12\xe6\x02\n" +
	"\vChangeStage\x12&.careeria.hiring.v1.ChangeStageRequest\x1a'.careeria.hiring.v1.ChangeStageResponse\"\x85\x02\x92A\xc0\x01\n" +
	"\x12Hiring Application\x12(Изменить этап отклика\x1amВыполняет допустимый переход с проверкой ожидаемой версии.*\x11HiringChangeStage\x88\xb5\x18\x01\x82\xd3\xe4\x93\x027:\x01*22/api/v1/hiring/applications/{application_id}/stage\x12\xda\x02\n" +
	"\x11RejectApplication\x12,.careeria.hiring.v1.RejectApplicationRequest\x1a-.careeria.hiring.v1.RejectApplicationResponse\"\xe7\x01\x92A\xa1\x01\n" +
	"\x12Hiring Application\x12\x1fОтклонить отклик\x1aQФиксирует отказ и причину в истории отклика.*\x17HiringRejectApplication\x88\xb5\x18\x01\x82\xd3\xe4\x93\x028:\x01*\"3/api/v1/hiring/applications/{application_id}/reject\x12\xc9\x02\n" +
	"\x13WithdrawApplication\x12..careeria.hiring.v1.WithdrawApplicationRequest\x1a/.careeria.hiring.v1.WithdrawApplicationResponse\"\xd0\x01\x92A\x88\x01\n" +
	"\x12Hiring Application\x12\x1dОтозвать отклик\x1a8Кандидат отзывает свой отклик.*\x19HiringWithdrawApplication\x88\xb5\x18\x01\x82\xd3\xe4\x93\x02::\x01*\"5/api/v1/hiring/applications/{application_id}/withdraw\x12\xcc\x02\n" +
	"\x0eGetApplication\x12).careeria.hiring.v1.GetApplicationRequest\x1a*.careeria.hiring.v1.GetApplicationResponse\"\xe2\x01\x92A\xa6\x01\n" +
	"\x12Hiring Application\x12\x1dПолучить отклик\x1a[Возвращает текущее состояние доступного отклика.*\x14HiringGetApplication\x88\xb5\x18\x01\x82\xd3\xe4\x93\x02.\x12,/api/v1/hiring/applications/{application_id}\x12\xec\x02\n" +
	"\x12GetPipelineHistory\x12-.careeria.hiring.v1.GetPipelineHistoryRequest\x1a..careeria.hiring.v1.GetPipelineHistoryResponse\"\xf6\x01\x92A\xb2\x01\n" +
	"\x12Hiring Application\x12,Получить историю этапов\x1aTВозвращает этапы отклика в порядке переходов.*\x18HiringGetPipelineHistory\x88\xb5\x18\x01\x82\xd3\xe4\x93\x026\x124/api/v1/hiring/applications/{application_id}/historyBHZFgithub.com/krackl1n/careeria/contracts/gen/careeria/hiring/v1;hiringv1b\x06proto3"

var (
	file_careeria_hiring_v1_application_service_proto_rawDescOnce sync.Once
	file_careeria_hiring_v1_application_service_proto_rawDescData []byte
)

func file_careeria_hiring_v1_application_service_proto_rawDescGZIP() []byte {
	file_careeria_hiring_v1_application_service_proto_rawDescOnce.Do(func() {
		file_careeria_hiring_v1_application_service_proto_rawDescData = protoimpl.X.CompressGZIP(unsafe.Slice(unsafe.StringData(file_careeria_hiring_v1_application_service_proto_rawDesc), len(file_careeria_hiring_v1_application_service_proto_rawDesc)))
	})
	return file_careeria_hiring_v1_application_service_proto_rawDescData
}

var file_careeria_hiring_v1_application_service_proto_msgTypes = make([]protoimpl.MessageInfo, 12)
var file_careeria_hiring_v1_application_service_proto_goTypes = []any{
	(*ApplyVacancyRequest)(nil),
	(*ApplyVacancyResponse)(nil),
	(*ChangeStageRequest)(nil),
	(*ChangeStageResponse)(nil),
	(*RejectApplicationRequest)(nil),
	(*RejectApplicationResponse)(nil),
	(*WithdrawApplicationRequest)(nil),
	(*WithdrawApplicationResponse)(nil),
	(*GetApplicationRequest)(nil),
	(*GetApplicationResponse)(nil),
	(*GetPipelineHistoryRequest)(nil),
	(*GetPipelineHistoryResponse)(nil),
	(PipelineStage)(0),
	(RejectCode)(0),
	(*Application)(nil),
	(*StageTransition)(nil),
}
var file_careeria_hiring_v1_application_service_proto_depIdxs = []int32{
	12,
	13,
	14,
	14,
	15,
	0,
	2,
	4,
	6,
	8,
	10,
	1,
	3,
	5,
	7,
	9,
	11,
	11,
	5,
	5,
	5,
	0,
}

func init() { file_careeria_hiring_v1_application_service_proto_init() }
func file_careeria_hiring_v1_application_service_proto_init() {
	if File_careeria_hiring_v1_application_service_proto != nil {
		return
	}
	file_careeria_hiring_v1_hiring_proto_init()
	type x struct{}
	out := protoimpl.TypeBuilder{
		File: protoimpl.DescBuilder{
			GoPackagePath: reflect.TypeOf(x{}).PkgPath(),
			RawDescriptor: unsafe.Slice(unsafe.StringData(file_careeria_hiring_v1_application_service_proto_rawDesc), len(file_careeria_hiring_v1_application_service_proto_rawDesc)),
			NumEnums:      0,
			NumMessages:   12,
			NumExtensions: 0,
			NumServices:   1,
		},
		GoTypes:           file_careeria_hiring_v1_application_service_proto_goTypes,
		DependencyIndexes: file_careeria_hiring_v1_application_service_proto_depIdxs,
		MessageInfos:      file_careeria_hiring_v1_application_service_proto_msgTypes,
	}.Build()
	File_careeria_hiring_v1_application_service_proto = out.File
	file_careeria_hiring_v1_application_service_proto_goTypes = nil
	file_careeria_hiring_v1_application_service_proto_depIdxs = nil
}
