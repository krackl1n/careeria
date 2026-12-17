// Code generated. DO NOT EDIT.

package companyv1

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

type RegistrationInput struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	LegalName     string                 `protobuf:"bytes,1,opt,name=legal_name,json=legalName,proto3" json:"legal_name,omitempty"`
	Country       string                 `protobuf:"bytes,2,opt,name=country,proto3" json:"country,omitempty"`
	Number        string                 `protobuf:"bytes,3,opt,name=number,proto3" json:"number,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *RegistrationInput) Reset() {
	*x = RegistrationInput{}
	mi := &file_careeria_company_v1_company_service_proto_msgTypes[0]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *RegistrationInput) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*RegistrationInput) ProtoMessage() {}

func (x *RegistrationInput) ProtoReflect() protoreflect.Message {
	mi := &file_careeria_company_v1_company_service_proto_msgTypes[0]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*RegistrationInput) Descriptor() ([]byte, []int) {
	return file_careeria_company_v1_company_service_proto_rawDescGZIP(), []int{0}
}

func (x *RegistrationInput) GetLegalName() string {
	if x != nil {
		return x.LegalName
	}
	return ""
}

func (x *RegistrationInput) GetCountry() string {
	if x != nil {
		return x.Country
	}
	return ""
}

func (x *RegistrationInput) GetNumber() string {
	if x != nil {
		return x.Number
	}
	return ""
}

type CompanyDetailsInput struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	Name          string                 `protobuf:"bytes,1,opt,name=name,proto3" json:"name,omitempty"`
	Description   string                 `protobuf:"bytes,2,opt,name=description,proto3" json:"description,omitempty"`
	WebsiteUrl    string                 `protobuf:"bytes,3,opt,name=website_url,json=websiteUrl,proto3" json:"website_url,omitempty"`
	Registration  *RegistrationInput     `protobuf:"bytes,4,opt,name=registration,proto3" json:"registration,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *CompanyDetailsInput) Reset() {
	*x = CompanyDetailsInput{}
	mi := &file_careeria_company_v1_company_service_proto_msgTypes[1]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *CompanyDetailsInput) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*CompanyDetailsInput) ProtoMessage() {}

func (x *CompanyDetailsInput) ProtoReflect() protoreflect.Message {
	mi := &file_careeria_company_v1_company_service_proto_msgTypes[1]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*CompanyDetailsInput) Descriptor() ([]byte, []int) {
	return file_careeria_company_v1_company_service_proto_rawDescGZIP(), []int{1}
}

func (x *CompanyDetailsInput) GetName() string {
	if x != nil {
		return x.Name
	}
	return ""
}

func (x *CompanyDetailsInput) GetDescription() string {
	if x != nil {
		return x.Description
	}
	return ""
}

func (x *CompanyDetailsInput) GetWebsiteUrl() string {
	if x != nil {
		return x.WebsiteUrl
	}
	return ""
}

func (x *CompanyDetailsInput) GetRegistration() *RegistrationInput {
	if x != nil {
		return x.Registration
	}
	return nil
}

type CreateCompanyRequest struct {
	state           protoimpl.MessageState `protogen:"open.v1"`
	CreateRequestId string                 `protobuf:"bytes,1,opt,name=create_request_id,json=createRequestId,proto3" json:"create_request_id,omitempty"`
	Details         *CompanyDetailsInput   `protobuf:"bytes,2,opt,name=details,proto3" json:"details,omitempty"`
	unknownFields   protoimpl.UnknownFields
	sizeCache       protoimpl.SizeCache
}

func (x *CreateCompanyRequest) Reset() {
	*x = CreateCompanyRequest{}
	mi := &file_careeria_company_v1_company_service_proto_msgTypes[2]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *CreateCompanyRequest) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*CreateCompanyRequest) ProtoMessage() {}

func (x *CreateCompanyRequest) ProtoReflect() protoreflect.Message {
	mi := &file_careeria_company_v1_company_service_proto_msgTypes[2]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*CreateCompanyRequest) Descriptor() ([]byte, []int) {
	return file_careeria_company_v1_company_service_proto_rawDescGZIP(), []int{2}
}

func (x *CreateCompanyRequest) GetCreateRequestId() string {
	if x != nil {
		return x.CreateRequestId
	}
	return ""
}

func (x *CreateCompanyRequest) GetDetails() *CompanyDetailsInput {
	if x != nil {
		return x.Details
	}
	return nil
}

type CreateCompanyResponse struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	Company       *Company               `protobuf:"bytes,1,opt,name=company,proto3" json:"company,omitempty"`
	Owner         *Member                `protobuf:"bytes,2,opt,name=owner,proto3" json:"owner,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *CreateCompanyResponse) Reset() {
	*x = CreateCompanyResponse{}
	mi := &file_careeria_company_v1_company_service_proto_msgTypes[3]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *CreateCompanyResponse) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*CreateCompanyResponse) ProtoMessage() {}

func (x *CreateCompanyResponse) ProtoReflect() protoreflect.Message {
	mi := &file_careeria_company_v1_company_service_proto_msgTypes[3]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*CreateCompanyResponse) Descriptor() ([]byte, []int) {
	return file_careeria_company_v1_company_service_proto_rawDescGZIP(), []int{3}
}

func (x *CreateCompanyResponse) GetCompany() *Company {
	if x != nil {
		return x.Company
	}
	return nil
}

func (x *CreateCompanyResponse) GetOwner() *Member {
	if x != nil {
		return x.Owner
	}
	return nil
}

type GetCompanyRequest struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	CompanyId     string                 `protobuf:"bytes,1,opt,name=company_id,json=companyId,proto3" json:"company_id,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *GetCompanyRequest) Reset() {
	*x = GetCompanyRequest{}
	mi := &file_careeria_company_v1_company_service_proto_msgTypes[4]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *GetCompanyRequest) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*GetCompanyRequest) ProtoMessage() {}

func (x *GetCompanyRequest) ProtoReflect() protoreflect.Message {
	mi := &file_careeria_company_v1_company_service_proto_msgTypes[4]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*GetCompanyRequest) Descriptor() ([]byte, []int) {
	return file_careeria_company_v1_company_service_proto_rawDescGZIP(), []int{4}
}

func (x *GetCompanyRequest) GetCompanyId() string {
	if x != nil {
		return x.CompanyId
	}
	return ""
}

type GetCompanyResponse struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	Company       *Company               `protobuf:"bytes,1,opt,name=company,proto3" json:"company,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *GetCompanyResponse) Reset() {
	*x = GetCompanyResponse{}
	mi := &file_careeria_company_v1_company_service_proto_msgTypes[5]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *GetCompanyResponse) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*GetCompanyResponse) ProtoMessage() {}

func (x *GetCompanyResponse) ProtoReflect() protoreflect.Message {
	mi := &file_careeria_company_v1_company_service_proto_msgTypes[5]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*GetCompanyResponse) Descriptor() ([]byte, []int) {
	return file_careeria_company_v1_company_service_proto_rawDescGZIP(), []int{5}
}

func (x *GetCompanyResponse) GetCompany() *Company {
	if x != nil {
		return x.Company
	}
	return nil
}

type UpdateCompanyRequest struct {
	state           protoimpl.MessageState `protogen:"open.v1"`
	CompanyId       string                 `protobuf:"bytes,1,opt,name=company_id,json=companyId,proto3" json:"company_id,omitempty"`
	ExpectedVersion int64                  `protobuf:"varint,2,opt,name=expected_version,json=expectedVersion,proto3" json:"expected_version,omitempty"`
	Details         *CompanyDetailsInput   `protobuf:"bytes,3,opt,name=details,proto3" json:"details,omitempty"`
	unknownFields   protoimpl.UnknownFields
	sizeCache       protoimpl.SizeCache
}

func (x *UpdateCompanyRequest) Reset() {
	*x = UpdateCompanyRequest{}
	mi := &file_careeria_company_v1_company_service_proto_msgTypes[6]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *UpdateCompanyRequest) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*UpdateCompanyRequest) ProtoMessage() {}

func (x *UpdateCompanyRequest) ProtoReflect() protoreflect.Message {
	mi := &file_careeria_company_v1_company_service_proto_msgTypes[6]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*UpdateCompanyRequest) Descriptor() ([]byte, []int) {
	return file_careeria_company_v1_company_service_proto_rawDescGZIP(), []int{6}
}

func (x *UpdateCompanyRequest) GetCompanyId() string {
	if x != nil {
		return x.CompanyId
	}
	return ""
}

func (x *UpdateCompanyRequest) GetExpectedVersion() int64 {
	if x != nil {
		return x.ExpectedVersion
	}
	return 0
}

func (x *UpdateCompanyRequest) GetDetails() *CompanyDetailsInput {
	if x != nil {
		return x.Details
	}
	return nil
}

type UpdateCompanyResponse struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	Company       *Company               `protobuf:"bytes,1,opt,name=company,proto3" json:"company,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *UpdateCompanyResponse) Reset() {
	*x = UpdateCompanyResponse{}
	mi := &file_careeria_company_v1_company_service_proto_msgTypes[7]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *UpdateCompanyResponse) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*UpdateCompanyResponse) ProtoMessage() {}

func (x *UpdateCompanyResponse) ProtoReflect() protoreflect.Message {
	mi := &file_careeria_company_v1_company_service_proto_msgTypes[7]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*UpdateCompanyResponse) Descriptor() ([]byte, []int) {
	return file_careeria_company_v1_company_service_proto_rawDescGZIP(), []int{7}
}

func (x *UpdateCompanyResponse) GetCompany() *Company {
	if x != nil {
		return x.Company
	}
	return nil
}

type SubmitVerificationRequest struct {
	state                  protoimpl.MessageState `protogen:"open.v1"`
	CompanyId              string                 `protobuf:"bytes,1,opt,name=company_id,json=companyId,proto3" json:"company_id,omitempty"`
	ExpectedCompanyVersion int64                  `protobuf:"varint,2,opt,name=expected_company_version,json=expectedCompanyVersion,proto3" json:"expected_company_version,omitempty"`
	CreateRequestId        string                 `protobuf:"bytes,3,opt,name=create_request_id,json=createRequestId,proto3" json:"create_request_id,omitempty"`
	unknownFields          protoimpl.UnknownFields
	sizeCache              protoimpl.SizeCache
}

func (x *SubmitVerificationRequest) Reset() {
	*x = SubmitVerificationRequest{}
	mi := &file_careeria_company_v1_company_service_proto_msgTypes[8]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *SubmitVerificationRequest) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*SubmitVerificationRequest) ProtoMessage() {}

func (x *SubmitVerificationRequest) ProtoReflect() protoreflect.Message {
	mi := &file_careeria_company_v1_company_service_proto_msgTypes[8]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*SubmitVerificationRequest) Descriptor() ([]byte, []int) {
	return file_careeria_company_v1_company_service_proto_rawDescGZIP(), []int{8}
}

func (x *SubmitVerificationRequest) GetCompanyId() string {
	if x != nil {
		return x.CompanyId
	}
	return ""
}

func (x *SubmitVerificationRequest) GetExpectedCompanyVersion() int64 {
	if x != nil {
		return x.ExpectedCompanyVersion
	}
	return 0
}

func (x *SubmitVerificationRequest) GetCreateRequestId() string {
	if x != nil {
		return x.CreateRequestId
	}
	return ""
}

type SubmitVerificationResponse struct {
	state               protoimpl.MessageState `protogen:"open.v1"`
	VerificationRequest *VerificationRequest   `protobuf:"bytes,1,opt,name=verification_request,json=verificationRequest,proto3" json:"verification_request,omitempty"`
	CompanyVersion      int64                  `protobuf:"varint,2,opt,name=company_version,json=companyVersion,proto3" json:"company_version,omitempty"`
	unknownFields       protoimpl.UnknownFields
	sizeCache           protoimpl.SizeCache
}

func (x *SubmitVerificationResponse) Reset() {
	*x = SubmitVerificationResponse{}
	mi := &file_careeria_company_v1_company_service_proto_msgTypes[9]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *SubmitVerificationResponse) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*SubmitVerificationResponse) ProtoMessage() {}

func (x *SubmitVerificationResponse) ProtoReflect() protoreflect.Message {
	mi := &file_careeria_company_v1_company_service_proto_msgTypes[9]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*SubmitVerificationResponse) Descriptor() ([]byte, []int) {
	return file_careeria_company_v1_company_service_proto_rawDescGZIP(), []int{9}
}

func (x *SubmitVerificationResponse) GetVerificationRequest() *VerificationRequest {
	if x != nil {
		return x.VerificationRequest
	}
	return nil
}

func (x *SubmitVerificationResponse) GetCompanyVersion() int64 {
	if x != nil {
		return x.CompanyVersion
	}
	return 0
}

type DecideVerificationRequest struct {
	state                  protoimpl.MessageState `protogen:"open.v1"`
	CompanyId              string                 `protobuf:"bytes,1,opt,name=company_id,json=companyId,proto3" json:"company_id,omitempty"`
	VerificationRequestId  string                 `protobuf:"bytes,2,opt,name=verification_request_id,json=verificationRequestId,proto3" json:"verification_request_id,omitempty"`
	ExpectedCompanyVersion int64                  `protobuf:"varint,3,opt,name=expected_company_version,json=expectedCompanyVersion,proto3" json:"expected_company_version,omitempty"`
	ExpectedVersion        int64                  `protobuf:"varint,4,opt,name=expected_version,json=expectedVersion,proto3" json:"expected_version,omitempty"`
	Decision               VerificationDecision   `protobuf:"varint,5,opt,name=decision,proto3,enum=careeria.company.v1.VerificationDecision" json:"decision,omitempty"`
	Reason                 string                 `protobuf:"bytes,6,opt,name=reason,proto3" json:"reason,omitempty"`
	unknownFields          protoimpl.UnknownFields
	sizeCache              protoimpl.SizeCache
}

func (x *DecideVerificationRequest) Reset() {
	*x = DecideVerificationRequest{}
	mi := &file_careeria_company_v1_company_service_proto_msgTypes[10]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *DecideVerificationRequest) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*DecideVerificationRequest) ProtoMessage() {}

func (x *DecideVerificationRequest) ProtoReflect() protoreflect.Message {
	mi := &file_careeria_company_v1_company_service_proto_msgTypes[10]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*DecideVerificationRequest) Descriptor() ([]byte, []int) {
	return file_careeria_company_v1_company_service_proto_rawDescGZIP(), []int{10}
}

func (x *DecideVerificationRequest) GetCompanyId() string {
	if x != nil {
		return x.CompanyId
	}
	return ""
}

func (x *DecideVerificationRequest) GetVerificationRequestId() string {
	if x != nil {
		return x.VerificationRequestId
	}
	return ""
}

func (x *DecideVerificationRequest) GetExpectedCompanyVersion() int64 {
	if x != nil {
		return x.ExpectedCompanyVersion
	}
	return 0
}

func (x *DecideVerificationRequest) GetExpectedVersion() int64 {
	if x != nil {
		return x.ExpectedVersion
	}
	return 0
}

func (x *DecideVerificationRequest) GetDecision() VerificationDecision {
	if x != nil {
		return x.Decision
	}
	return VerificationDecision_VERIFICATION_DECISION_UNSPECIFIED
}

func (x *DecideVerificationRequest) GetReason() string {
	if x != nil {
		return x.Reason
	}
	return ""
}

type DecideVerificationResponse struct {
	state               protoimpl.MessageState `protogen:"open.v1"`
	VerificationRequest *VerificationRequest   `protobuf:"bytes,1,opt,name=verification_request,json=verificationRequest,proto3" json:"verification_request,omitempty"`
	CompanyVersion      int64                  `protobuf:"varint,2,opt,name=company_version,json=companyVersion,proto3" json:"company_version,omitempty"`
	unknownFields       protoimpl.UnknownFields
	sizeCache           protoimpl.SizeCache
}

func (x *DecideVerificationResponse) Reset() {
	*x = DecideVerificationResponse{}
	mi := &file_careeria_company_v1_company_service_proto_msgTypes[11]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *DecideVerificationResponse) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*DecideVerificationResponse) ProtoMessage() {}

func (x *DecideVerificationResponse) ProtoReflect() protoreflect.Message {
	mi := &file_careeria_company_v1_company_service_proto_msgTypes[11]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*DecideVerificationResponse) Descriptor() ([]byte, []int) {
	return file_careeria_company_v1_company_service_proto_rawDescGZIP(), []int{11}
}

func (x *DecideVerificationResponse) GetVerificationRequest() *VerificationRequest {
	if x != nil {
		return x.VerificationRequest
	}
	return nil
}

func (x *DecideVerificationResponse) GetCompanyVersion() int64 {
	if x != nil {
		return x.CompanyVersion
	}
	return 0
}

type BlockCompanyRequest struct {
	state           protoimpl.MessageState `protogen:"open.v1"`
	CompanyId       string                 `protobuf:"bytes,1,opt,name=company_id,json=companyId,proto3" json:"company_id,omitempty"`
	ExpectedVersion int64                  `protobuf:"varint,2,opt,name=expected_version,json=expectedVersion,proto3" json:"expected_version,omitempty"`
	Reason          string                 `protobuf:"bytes,3,opt,name=reason,proto3" json:"reason,omitempty"`
	unknownFields   protoimpl.UnknownFields
	sizeCache       protoimpl.SizeCache
}

func (x *BlockCompanyRequest) Reset() {
	*x = BlockCompanyRequest{}
	mi := &file_careeria_company_v1_company_service_proto_msgTypes[12]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *BlockCompanyRequest) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*BlockCompanyRequest) ProtoMessage() {}

func (x *BlockCompanyRequest) ProtoReflect() protoreflect.Message {
	mi := &file_careeria_company_v1_company_service_proto_msgTypes[12]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*BlockCompanyRequest) Descriptor() ([]byte, []int) {
	return file_careeria_company_v1_company_service_proto_rawDescGZIP(), []int{12}
}

func (x *BlockCompanyRequest) GetCompanyId() string {
	if x != nil {
		return x.CompanyId
	}
	return ""
}

func (x *BlockCompanyRequest) GetExpectedVersion() int64 {
	if x != nil {
		return x.ExpectedVersion
	}
	return 0
}

func (x *BlockCompanyRequest) GetReason() string {
	if x != nil {
		return x.Reason
	}
	return ""
}

type BlockCompanyResponse struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	Company       *Company               `protobuf:"bytes,1,opt,name=company,proto3" json:"company,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *BlockCompanyResponse) Reset() {
	*x = BlockCompanyResponse{}
	mi := &file_careeria_company_v1_company_service_proto_msgTypes[13]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *BlockCompanyResponse) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*BlockCompanyResponse) ProtoMessage() {}

func (x *BlockCompanyResponse) ProtoReflect() protoreflect.Message {
	mi := &file_careeria_company_v1_company_service_proto_msgTypes[13]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*BlockCompanyResponse) Descriptor() ([]byte, []int) {
	return file_careeria_company_v1_company_service_proto_rawDescGZIP(), []int{13}
}

func (x *BlockCompanyResponse) GetCompany() *Company {
	if x != nil {
		return x.Company
	}
	return nil
}

type UnblockCompanyRequest struct {
	state           protoimpl.MessageState `protogen:"open.v1"`
	CompanyId       string                 `protobuf:"bytes,1,opt,name=company_id,json=companyId,proto3" json:"company_id,omitempty"`
	ExpectedVersion int64                  `protobuf:"varint,2,opt,name=expected_version,json=expectedVersion,proto3" json:"expected_version,omitempty"`
	Reason          string                 `protobuf:"bytes,3,opt,name=reason,proto3" json:"reason,omitempty"`
	unknownFields   protoimpl.UnknownFields
	sizeCache       protoimpl.SizeCache
}

func (x *UnblockCompanyRequest) Reset() {
	*x = UnblockCompanyRequest{}
	mi := &file_careeria_company_v1_company_service_proto_msgTypes[14]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *UnblockCompanyRequest) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*UnblockCompanyRequest) ProtoMessage() {}

func (x *UnblockCompanyRequest) ProtoReflect() protoreflect.Message {
	mi := &file_careeria_company_v1_company_service_proto_msgTypes[14]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*UnblockCompanyRequest) Descriptor() ([]byte, []int) {
	return file_careeria_company_v1_company_service_proto_rawDescGZIP(), []int{14}
}

func (x *UnblockCompanyRequest) GetCompanyId() string {
	if x != nil {
		return x.CompanyId
	}
	return ""
}

func (x *UnblockCompanyRequest) GetExpectedVersion() int64 {
	if x != nil {
		return x.ExpectedVersion
	}
	return 0
}

func (x *UnblockCompanyRequest) GetReason() string {
	if x != nil {
		return x.Reason
	}
	return ""
}

type UnblockCompanyResponse struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	Company       *Company               `protobuf:"bytes,1,opt,name=company,proto3" json:"company,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *UnblockCompanyResponse) Reset() {
	*x = UnblockCompanyResponse{}
	mi := &file_careeria_company_v1_company_service_proto_msgTypes[15]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *UnblockCompanyResponse) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*UnblockCompanyResponse) ProtoMessage() {}

func (x *UnblockCompanyResponse) ProtoReflect() protoreflect.Message {
	mi := &file_careeria_company_v1_company_service_proto_msgTypes[15]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*UnblockCompanyResponse) Descriptor() ([]byte, []int) {
	return file_careeria_company_v1_company_service_proto_rawDescGZIP(), []int{15}
}

func (x *UnblockCompanyResponse) GetCompany() *Company {
	if x != nil {
		return x.Company
	}
	return nil
}

type GetVerificationRequestRequest struct {
	state                 protoimpl.MessageState `protogen:"open.v1"`
	CompanyId             string                 `protobuf:"bytes,1,opt,name=company_id,json=companyId,proto3" json:"company_id,omitempty"`
	VerificationRequestId string                 `protobuf:"bytes,2,opt,name=verification_request_id,json=verificationRequestId,proto3" json:"verification_request_id,omitempty"`
	unknownFields         protoimpl.UnknownFields
	sizeCache             protoimpl.SizeCache
}

func (x *GetVerificationRequestRequest) Reset() {
	*x = GetVerificationRequestRequest{}
	mi := &file_careeria_company_v1_company_service_proto_msgTypes[16]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *GetVerificationRequestRequest) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*GetVerificationRequestRequest) ProtoMessage() {}

func (x *GetVerificationRequestRequest) ProtoReflect() protoreflect.Message {
	mi := &file_careeria_company_v1_company_service_proto_msgTypes[16]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*GetVerificationRequestRequest) Descriptor() ([]byte, []int) {
	return file_careeria_company_v1_company_service_proto_rawDescGZIP(), []int{16}
}

func (x *GetVerificationRequestRequest) GetCompanyId() string {
	if x != nil {
		return x.CompanyId
	}
	return ""
}

func (x *GetVerificationRequestRequest) GetVerificationRequestId() string {
	if x != nil {
		return x.VerificationRequestId
	}
	return ""
}

type GetVerificationRequestResponse struct {
	state               protoimpl.MessageState `protogen:"open.v1"`
	VerificationRequest *VerificationRequest   `protobuf:"bytes,1,opt,name=verification_request,json=verificationRequest,proto3" json:"verification_request,omitempty"`
	CompanyVersion      int64                  `protobuf:"varint,2,opt,name=company_version,json=companyVersion,proto3" json:"company_version,omitempty"`
	unknownFields       protoimpl.UnknownFields
	sizeCache           protoimpl.SizeCache
}

func (x *GetVerificationRequestResponse) Reset() {
	*x = GetVerificationRequestResponse{}
	mi := &file_careeria_company_v1_company_service_proto_msgTypes[17]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *GetVerificationRequestResponse) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*GetVerificationRequestResponse) ProtoMessage() {}

func (x *GetVerificationRequestResponse) ProtoReflect() protoreflect.Message {
	mi := &file_careeria_company_v1_company_service_proto_msgTypes[17]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*GetVerificationRequestResponse) Descriptor() ([]byte, []int) {
	return file_careeria_company_v1_company_service_proto_rawDescGZIP(), []int{17}
}

func (x *GetVerificationRequestResponse) GetVerificationRequest() *VerificationRequest {
	if x != nil {
		return x.VerificationRequest
	}
	return nil
}

func (x *GetVerificationRequestResponse) GetCompanyVersion() int64 {
	if x != nil {
		return x.CompanyVersion
	}
	return 0
}

type ListVerificationRequestsRequest struct {
	state         protoimpl.MessageState      `protogen:"open.v1"`
	CompanyId     string                      `protobuf:"bytes,1,opt,name=company_id,json=companyId,proto3" json:"company_id,omitempty"`
	Statuses      []VerificationRequestStatus `protobuf:"varint,2,rep,packed,name=statuses,proto3,enum=careeria.company.v1.VerificationRequestStatus" json:"statuses,omitempty"`
	PageSize      int32                       `protobuf:"varint,3,opt,name=page_size,json=pageSize,proto3" json:"page_size,omitempty"`
	PageToken     string                      `protobuf:"bytes,4,opt,name=page_token,json=pageToken,proto3" json:"page_token,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *ListVerificationRequestsRequest) Reset() {
	*x = ListVerificationRequestsRequest{}
	mi := &file_careeria_company_v1_company_service_proto_msgTypes[18]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *ListVerificationRequestsRequest) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*ListVerificationRequestsRequest) ProtoMessage() {}

func (x *ListVerificationRequestsRequest) ProtoReflect() protoreflect.Message {
	mi := &file_careeria_company_v1_company_service_proto_msgTypes[18]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*ListVerificationRequestsRequest) Descriptor() ([]byte, []int) {
	return file_careeria_company_v1_company_service_proto_rawDescGZIP(), []int{18}
}

func (x *ListVerificationRequestsRequest) GetCompanyId() string {
	if x != nil {
		return x.CompanyId
	}
	return ""
}

func (x *ListVerificationRequestsRequest) GetStatuses() []VerificationRequestStatus {
	if x != nil {
		return x.Statuses
	}
	return nil
}

func (x *ListVerificationRequestsRequest) GetPageSize() int32 {
	if x != nil {
		return x.PageSize
	}
	return 0
}

func (x *ListVerificationRequestsRequest) GetPageToken() string {
	if x != nil {
		return x.PageToken
	}
	return ""
}

type ListVerificationRequestsResponse struct {
	state                protoimpl.MessageState `protogen:"open.v1"`
	VerificationRequests []*VerificationRequest `protobuf:"bytes,1,rep,name=verification_requests,json=verificationRequests,proto3" json:"verification_requests,omitempty"`
	NextPageToken        string                 `protobuf:"bytes,2,opt,name=next_page_token,json=nextPageToken,proto3" json:"next_page_token,omitempty"`
	CompanyVersion       int64                  `protobuf:"varint,3,opt,name=company_version,json=companyVersion,proto3" json:"company_version,omitempty"`
	unknownFields        protoimpl.UnknownFields
	sizeCache            protoimpl.SizeCache
}

func (x *ListVerificationRequestsResponse) Reset() {
	*x = ListVerificationRequestsResponse{}
	mi := &file_careeria_company_v1_company_service_proto_msgTypes[19]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *ListVerificationRequestsResponse) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*ListVerificationRequestsResponse) ProtoMessage() {}

func (x *ListVerificationRequestsResponse) ProtoReflect() protoreflect.Message {
	mi := &file_careeria_company_v1_company_service_proto_msgTypes[19]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*ListVerificationRequestsResponse) Descriptor() ([]byte, []int) {
	return file_careeria_company_v1_company_service_proto_rawDescGZIP(), []int{19}
}

func (x *ListVerificationRequestsResponse) GetVerificationRequests() []*VerificationRequest {
	if x != nil {
		return x.VerificationRequests
	}
	return nil
}

func (x *ListVerificationRequestsResponse) GetNextPageToken() string {
	if x != nil {
		return x.NextPageToken
	}
	return ""
}

func (x *ListVerificationRequestsResponse) GetCompanyVersion() int64 {
	if x != nil {
		return x.CompanyVersion
	}
	return 0
}

var File_careeria_company_v1_company_service_proto protoreflect.FileDescriptor

const file_careeria_company_v1_company_service_proto_rawDesc = "" +
	"\n" +
	")careeria/company/v1/company_service.proto\x12\x13careeria.company.v1\x1a%authentication/policy/v1/policy.proto\x1a!careeria/company/v1/company.proto\x1a\x1cgoogle/api/annotations.proto\x1a\x1fgoogle/api/field_behavior.proto\x1a.protoc-gen-openapiv2/options/annotations.proto\x1a\x17validate/validate.proto\"z\n" +
	"\x11RegistrationInput\x12\x1d\n" +
	"\n" +
	"legal_name\x18\x01 \x01(\tR\tlegalName\x12.\n" +
	"\acountry\x18\x02 \x01(\tB\x14\xfaB\x11r\x0f2\r^([A-Z]{2})?$R\acountry\x12\x16\n" +
	"\x06number\x18\x03 \x01(\tR\x06number\"\xe1\x01\n" +
	"\x13CompanyDetailsInput\x12\"\n" +
	"\x04name\x18\x01 \x01(\tB\x0e\xe0A\x02\xfaB\br\x06\x10\x012\x02\\SR\x04name\x12 \n" +
	"\vdescription\x18\x02 \x01(\tR\vdescription\x128\n" +
	"\vwebsite_url\x18\x03 \x01(\tB\x17\xfaB\x14r\x122\n" +
	"^https?://\xd0\x01\x01\x88\x01\x01R\n" +
	"websiteUrl\x12J\n" +
	"\fregistration\x18\x04 \x01(\v2&.careeria.company.v1.RegistrationInputR\fregistration\"\xa0\x01\n" +
	"\x14CreateCompanyRequest\x127\n" +
	"\x11create_request_id\x18\x01 \x01(\tB\v\xe0A\x02\xfaB\x05r\x03\xb0\x01\x01R\x0fcreateRequestId\x12O\n" +
	"\adetails\x18\x02 \x01(\v2(.careeria.company.v1.CompanyDetailsInputB\v\xe0A\x02\xfaB\x05\x8a\x01\x02\x10\x01R\adetails\"\x82\x01\n" +
	"\x15CreateCompanyResponse\x126\n" +
	"\acompany\x18\x01 \x01(\v2\x1c.careeria.company.v1.CompanyR\acompany\x121\n" +
	"\x05owner\x18\x02 \x01(\v2\x1b.careeria.company.v1.MemberR\x05owner\"?\n" +
	"\x11GetCompanyRequest\x12*\n" +
	"\n" +
	"company_id\x18\x01 \x01(\tB\v\xe0A\x02\xfaB\x05r\x03\xb0\x01\x01R\tcompanyId\"L\n" +
	"\x12GetCompanyResponse\x126\n" +
	"\acompany\x18\x01 \x01(\v2\x1c.careeria.company.v1.CompanyR\acompany\"\xca\x01\n" +
	"\x14UpdateCompanyRequest\x12*\n" +
	"\n" +
	"company_id\x18\x01 \x01(\tB\v\xe0A\x02\xfaB\x05r\x03\xb0\x01\x01R\tcompanyId\x125\n" +
	"\x10expected_version\x18\x02 \x01(\x03B\n" +
	"\xe0A\x02\xfaB\x04\"\x02 \x00R\x0fexpectedVersion\x12O\n" +
	"\adetails\x18\x03 \x01(\v2(.careeria.company.v1.CompanyDetailsInputB\v\xe0A\x02\xfaB\x05\x8a\x01\x02\x10\x01R\adetails\"O\n" +
	"\x15UpdateCompanyResponse\x126\n" +
	"\acompany\x18\x01 \x01(\v2\x1c.careeria.company.v1.CompanyR\acompany\"\xc6\x01\n" +
	"\x19SubmitVerificationRequest\x12*\n" +
	"\n" +
	"company_id\x18\x01 \x01(\tB\v\xe0A\x02\xfaB\x05r\x03\xb0\x01\x01R\tcompanyId\x12D\n" +
	"\x18expected_company_version\x18\x02 \x01(\x03B\n" +
	"\xe0A\x02\xfaB\x04\"\x02 \x00R\x16expectedCompanyVersion\x127\n" +
	"\x11create_request_id\x18\x03 \x01(\tB\v\xe0A\x02\xfaB\x05r\x03\xb0\x01\x01R\x0fcreateRequestId\"\xa2\x01\n" +
	"\x1aSubmitVerificationResponse\x12[\n" +
	"\x14verification_request\x18\x01 \x01(\v2(.careeria.company.v1.VerificationRequestR\x13verificationRequest\x12'\n" +
	"\x0fcompany_version\x18\x02 \x01(\x03R\x0ecompanyVersion\"\xf7\x02\n" +
	"\x19DecideVerificationRequest\x12*\n" +
	"\n" +
	"company_id\x18\x01 \x01(\tB\v\xe0A\x02\xfaB\x05r\x03\xb0\x01\x01R\tcompanyId\x12C\n" +
	"\x17verification_request_id\x18\x02 \x01(\tB\v\xe0A\x02\xfaB\x05r\x03\xb0\x01\x01R\x15verificationRequestId\x12D\n" +
	"\x18expected_company_version\x18\x03 \x01(\x03B\n" +
	"\xe0A\x02\xfaB\x04\"\x02 \x00R\x16expectedCompanyVersion\x125\n" +
	"\x10expected_version\x18\x04 \x01(\x03B\n" +
	"\xe0A\x02\xfaB\x04\"\x02 \x00R\x0fexpectedVersion\x12T\n" +
	"\bdecision\x18\x05 \x01(\x0e2).careeria.company.v1.VerificationDecisionB\r\xe0A\x02\xfaB\a\x82\x01\x04\x10\x01 \x00R\bdecision\x12\x16\n" +
	"\x06reason\x18\x06 \x01(\tR\x06reason\"\xa2\x01\n" +
	"\x1aDecideVerificationResponse\x12[\n" +
	"\x14verification_request\x18\x01 \x01(\v2(.careeria.company.v1.VerificationRequestR\x13verificationRequest\x12'\n" +
	"\x0fcompany_version\x18\x02 \x01(\x03R\x0ecompanyVersion\"\xa0\x01\n" +
	"\x13BlockCompanyRequest\x12*\n" +
	"\n" +
	"company_id\x18\x01 \x01(\tB\v\xe0A\x02\xfaB\x05r\x03\xb0\x01\x01R\tcompanyId\x125\n" +
	"\x10expected_version\x18\x02 \x01(\x03B\n" +
	"\xe0A\x02\xfaB\x04\"\x02 \x00R\x0fexpectedVersion\x12&\n" +
	"\x06reason\x18\x03 \x01(\tB\x0e\xe0A\x02\xfaB\br\x06\x10\x012\x02\\SR\x06reason\"N\n" +
	"\x14BlockCompanyResponse\x126\n" +
	"\acompany\x18\x01 \x01(\v2\x1c.careeria.company.v1.CompanyR\acompany\"\x92\x01\n" +
	"\x15UnblockCompanyRequest\x12*\n" +
	"\n" +
	"company_id\x18\x01 \x01(\tB\v\xe0A\x02\xfaB\x05r\x03\xb0\x01\x01R\tcompanyId\x125\n" +
	"\x10expected_version\x18\x02 \x01(\x03B\n" +
	"\xe0A\x02\xfaB\x04\"\x02 \x00R\x0fexpectedVersion\x12\x16\n" +
	"\x06reason\x18\x03 \x01(\tR\x06reason\"P\n" +
	"\x16UnblockCompanyResponse\x126\n" +
	"\acompany\x18\x01 \x01(\v2\x1c.careeria.company.v1.CompanyR\acompany\"\x90\x01\n" +
	"\x1dGetVerificationRequestRequest\x12*\n" +
	"\n" +
	"company_id\x18\x01 \x01(\tB\v\xe0A\x02\xfaB\x05r\x03\xb0\x01\x01R\tcompanyId\x12C\n" +
	"\x17verification_request_id\x18\x02 \x01(\tB\v\xe0A\x02\xfaB\x05r\x03\xb0\x01\x01R\x15verificationRequestId\"\xa6\x01\n" +
	"\x1eGetVerificationRequestResponse\x12[\n" +
	"\x14verification_request\x18\x01 \x01(\v2(.careeria.company.v1.VerificationRequestR\x13verificationRequest\x12'\n" +
	"\x0fcompany_version\x18\x02 \x01(\x03R\x0ecompanyVersion\"\xfb\x01\n" +
	"\x1fListVerificationRequestsRequest\x12*\n" +
	"\n" +
	"company_id\x18\x01 \x01(\tB\v\xe0A\x02\xfaB\x05r\x03\xb0\x01\x01R\tcompanyId\x12b\n" +
	"\bstatuses\x18\x02 \x03(\x0e2..careeria.company.v1.VerificationRequestStatusB\x16\xe0A\x02\xfaB\x10\x92\x01\r\b\x01\x18\x01\"\a\x82\x01\x04\x10\x01 \x00R\bstatuses\x12)\n" +
	"\tpage_size\x18\x03 \x01(\x05B\f\xe0A\x02\xfaB\x06\x1a\x04\x18d(\x01R\bpageSize\x12\x1d\n" +
	"\n" +
	"page_token\x18\x04 \x01(\tR\tpageToken\"\xd2\x01\n" +
	" ListVerificationRequestsResponse\x12]\n" +
	"\x15verification_requests\x18\x01 \x03(\v2(.careeria.company.v1.VerificationRequestR\x14verificationRequests\x12&\n" +
	"\x0fnext_page_token\x18\x02 \x01(\tR\rnextPageToken\x12'\n" +
	"\x0fcompany_version\x18\x03 \x01(\x03R\x0ecompanyVersion2\xc9#\n" +
	"\x0eCompanyService\x12\xc5\x03\n" +
	"\rCreateCompany\x12).careeria.company.v1.CreateCompanyRequest\x1a*.careeria.company.v1.CreateCompanyResponse\"\xdc\x02\x92A\xb8\x02\n" +
	"\x12Company Management\x12\x1fСоздать компанию\x1a\xea\x01Создаёт ACTIVE-компанию и первое ACTIVE OWNER-членство атомарно; повтор create_request_id с теми же данными возвращает ранее созданную компанию.*\x14CompanyCreateCompany\x88\xb5\x18\x01\x82\xd3\xe4\x93\x02\x16:\x01*\"\x11/api/v1/companies\x12\x85\x03\n" +
	"\n" +
	"GetCompany\x12&.careeria.company.v1.GetCompanyRequest\x1a'.careeria.company.v1.GetCompanyResponse\"\xa5\x02\x92A\xf7\x01\n" +
	"\x12Company Management\x12!Получить компанию\x1a\xaa\x01Возвращает разрешённое представление компании и состояние верификации по последней заявке.*\x11CompanyGetCompany\x88\xb5\x18\x01\x82\xd3\xe4\x93\x02 \x12\x1e/api/v1/companies/{company_id}\x12\xff\x03\n" +
	"\rUpdateCompany\x12).careeria.company.v1.UpdateCompanyRequest\x1a*.careeria.company.v1.UpdateCompanyResponse\"\x96\x03\x92A\xe5\x02\n" +
	"\x12Company Management\x125Изменить сведения о компании\x1a\x81\x02Полностью заменяет сведения компании; изменение проверяемых реквизитов отменяет PENDING-заявку или переводит APPROVED в SUPERSEDED в той же транзакции.*\x14CompanyUpdateCompany\x88\xb5\x18\x01\x82\xd3\xe4\x93\x02#:\x01*\x1a\x1e/api/v1/companies/{company_id}\x12\xb5\x04\n" +
	"\x12SubmitVerification\x12..careeria.company.v1.SubmitVerificationRequest\x1a/.careeria.company.v1.SubmitVerificationResponse\"\xbd\x03\x92A\xf6\x02\n" +
	"\x12Company Management\x123Подать компанию на проверку\x1a\x8f\x02Создаёт заявку со снимком юридического названия, страны и регистрационного номера из актуальной компании; параллельная PENDING-заявка не допускается.*\x19CompanySubmitVerification\x88\xb5\x18\x01\x82\xd3\xe4\x93\x029:\x01*\"4/api/v1/companies/{company_id}/verification-requests\x12\xc4\x04\n" +
	"\x12DecideVerification\x12..careeria.company.v1.DecideVerificationRequest\x1a/.careeria.company.v1.DecideVerificationResponse\"\xcc\x03\x92A\xe2\x02\n" +
	"\x12Company Management\x127Принять решение о верификации\x1a\xf7\x01Уполномоченный платформенный проверяющий подтверждает или отклоняет актуальную PENDING-заявку; устаревшие реквизиты не подтверждаются.*\x19CompanyDecideVerification\x88\xb5\x18\x01\x82\xd3\xe4\x93\x02\\:\x01*\"W/api/v1/companies/{company_id}/verification-requests/{verification_request_id}/decision\x12\xbb\x03\n" +
	"\fBlockCompany\x12(.careeria.company.v1.BlockCompanyRequest\x1a).careeria.company.v1.BlockCompanyResponse\"\xd5\x02\x92A\x9e\x02\n" +
	"\x12Company Management\x12+Заблокировать компанию\x1a\xc5\x01Уполномоченный платформенный оператор блокирует компанию с причиной; членства и верификация не удаляются.*\x13CompanyBlockCompany\x88\xb5\x18\x01\x82\xd3\xe4\x93\x02):\x01*\"$/api/v1/companies/{company_id}/block\x12\xcb\x03\n" +
	"\x0eUnblockCompany\x12*.careeria.company.v1.UnblockCompanyRequest\x1a+.careeria.company.v1.UnblockCompanyResponse\"\xdf\x02\x92A\xa6\x02\n" +
	"\x12Company Management\x12-Разблокировать компанию\x1a\xc9\x01Уполномоченный платформенный оператор возвращает компанию в ACTIVE без автоматического изменения верификации.*\x15CompanyUnblockCompany\x88\xb5\x18\x01\x82\xd3\xe4\x93\x02+:\x01*\"&/api/v1/companies/{company_id}/unblock\x12\xc6\x04\n" +
	"\x16GetVerificationRequest\x122.careeria.company.v1.GetVerificationRequestRequest\x1a3.careeria.company.v1.GetVerificationRequestResponse\"\xc2\x03\x92A\xe4\x02\n" +
	"\x12Company Management\x123Получить заявку на проверку\x1a\xf9\x01Возвращает снимок реквизитов и решение по конкретной доступной заявке; право проверяющего проверяется отдельно от корпоративной роли.*\x1dCompanyGetVerificationRequest\x88\xb5\x18\x01\x82\xd3\xe4\x93\x02P\x12N/api/v1/companies/{company_id}/verification-requests/{verification_request_id}\x12\x90\x04\n" +
	"\x18ListVerificationRequests\x124.careeria.company.v1.ListVerificationRequestsRequest\x1a5.careeria.company.v1.ListVerificationRequestsResponse\"\x86\x03\x92A\xc2\x02\n" +
	"\x12Company Management\x120Получить историю проверок\x1a\xd8\x01Возвращает страницу доступных заявок с указанными состояниями по убыванию ordinal; page_token связан с компанией и фильтрами.*\x1fCompanyListVerificationRequests\x88\xb5\x18\x01\x82\xd3\xe4\x93\x026\x124/api/v1/companies/{company_id}/verification-requestsBJZHgithub.com/krackl1n/careeria/contracts/gen/careeria/company/v1;companyv1b\x06proto3"

var (
	file_careeria_company_v1_company_service_proto_rawDescOnce sync.Once
	file_careeria_company_v1_company_service_proto_rawDescData []byte
)

func file_careeria_company_v1_company_service_proto_rawDescGZIP() []byte {
	file_careeria_company_v1_company_service_proto_rawDescOnce.Do(func() {
		file_careeria_company_v1_company_service_proto_rawDescData = protoimpl.X.CompressGZIP(unsafe.Slice(unsafe.StringData(file_careeria_company_v1_company_service_proto_rawDesc), len(file_careeria_company_v1_company_service_proto_rawDesc)))
	})
	return file_careeria_company_v1_company_service_proto_rawDescData
}

var file_careeria_company_v1_company_service_proto_msgTypes = make([]protoimpl.MessageInfo, 20)
var file_careeria_company_v1_company_service_proto_goTypes = []any{
	(*RegistrationInput)(nil),
	(*CompanyDetailsInput)(nil),
	(*CreateCompanyRequest)(nil),
	(*CreateCompanyResponse)(nil),
	(*GetCompanyRequest)(nil),
	(*GetCompanyResponse)(nil),
	(*UpdateCompanyRequest)(nil),
	(*UpdateCompanyResponse)(nil),
	(*SubmitVerificationRequest)(nil),
	(*SubmitVerificationResponse)(nil),
	(*DecideVerificationRequest)(nil),
	(*DecideVerificationResponse)(nil),
	(*BlockCompanyRequest)(nil),
	(*BlockCompanyResponse)(nil),
	(*UnblockCompanyRequest)(nil),
	(*UnblockCompanyResponse)(nil),
	(*GetVerificationRequestRequest)(nil),
	(*GetVerificationRequestResponse)(nil),
	(*ListVerificationRequestsRequest)(nil),
	(*ListVerificationRequestsResponse)(nil),
	(*Company)(nil),
	(*Member)(nil),
	(*VerificationRequest)(nil),
	(VerificationDecision)(0),
	(VerificationRequestStatus)(0),
}
var file_careeria_company_v1_company_service_proto_depIdxs = []int32{
	0,
	1,
	20,
	21,
	20,
	1,
	20,
	22,
	23,
	22,
	20,
	20,
	22,
	24,
	22,
	2,
	4,
	6,
	8,
	10,
	12,
	14,
	16,
	18,
	3,
	5,
	7,
	9,
	11,
	13,
	15,
	17,
	19,
	24,
	15,
	15,
	15,
	0,
}

func init() { file_careeria_company_v1_company_service_proto_init() }
func file_careeria_company_v1_company_service_proto_init() {
	if File_careeria_company_v1_company_service_proto != nil {
		return
	}
	file_careeria_company_v1_company_proto_init()
	type x struct{}
	out := protoimpl.TypeBuilder{
		File: protoimpl.DescBuilder{
			GoPackagePath: reflect.TypeOf(x{}).PkgPath(),
			RawDescriptor: unsafe.Slice(unsafe.StringData(file_careeria_company_v1_company_service_proto_rawDesc), len(file_careeria_company_v1_company_service_proto_rawDesc)),
			NumEnums:      0,
			NumMessages:   20,
			NumExtensions: 0,
			NumServices:   1,
		},
		GoTypes:           file_careeria_company_v1_company_service_proto_goTypes,
		DependencyIndexes: file_careeria_company_v1_company_service_proto_depIdxs,
		MessageInfos:      file_careeria_company_v1_company_service_proto_msgTypes,
	}.Build()
	File_careeria_company_v1_company_service_proto = out.File
	file_careeria_company_v1_company_service_proto_goTypes = nil
	file_careeria_company_v1_company_service_proto_depIdxs = nil
}
