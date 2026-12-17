// Code generated. DO NOT EDIT.

package hiringv1

import (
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

type CreateOfferRequest struct {
	state                      protoimpl.MessageState `protogen:"open.v1"`
	ApplicationId              string                 `protobuf:"bytes,1,opt,name=application_id,json=applicationId,proto3" json:"application_id,omitempty"`
	ExpectedApplicationVersion int64                  `protobuf:"varint,2,opt,name=expected_application_version,json=expectedApplicationVersion,proto3" json:"expected_application_version,omitempty"`
	Compensation               int64                  `protobuf:"varint,3,opt,name=compensation,proto3" json:"compensation,omitempty"`
	Currency                   string                 `protobuf:"bytes,4,opt,name=currency,proto3" json:"currency,omitempty"`
	Grade                      string                 `protobuf:"bytes,5,opt,name=grade,proto3" json:"grade,omitempty"`
	ExpiresAt                  *timestamppb.Timestamp `protobuf:"bytes,6,opt,name=expires_at,json=expiresAt,proto3" json:"expires_at,omitempty"`
	unknownFields              protoimpl.UnknownFields
	sizeCache                  protoimpl.SizeCache
}

func (x *CreateOfferRequest) Reset() {
	*x = CreateOfferRequest{}
	mi := &file_careeria_hiring_v1_offer_service_proto_msgTypes[0]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *CreateOfferRequest) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*CreateOfferRequest) ProtoMessage() {}

func (x *CreateOfferRequest) ProtoReflect() protoreflect.Message {
	mi := &file_careeria_hiring_v1_offer_service_proto_msgTypes[0]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*CreateOfferRequest) Descriptor() ([]byte, []int) {
	return file_careeria_hiring_v1_offer_service_proto_rawDescGZIP(), []int{0}
}

func (x *CreateOfferRequest) GetApplicationId() string {
	if x != nil {
		return x.ApplicationId
	}
	return ""
}

func (x *CreateOfferRequest) GetExpectedApplicationVersion() int64 {
	if x != nil {
		return x.ExpectedApplicationVersion
	}
	return 0
}

func (x *CreateOfferRequest) GetCompensation() int64 {
	if x != nil {
		return x.Compensation
	}
	return 0
}

func (x *CreateOfferRequest) GetCurrency() string {
	if x != nil {
		return x.Currency
	}
	return ""
}

func (x *CreateOfferRequest) GetGrade() string {
	if x != nil {
		return x.Grade
	}
	return ""
}

func (x *CreateOfferRequest) GetExpiresAt() *timestamppb.Timestamp {
	if x != nil {
		return x.ExpiresAt
	}
	return nil
}

type CreateOfferResponse struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	OfferId       string                 `protobuf:"bytes,1,opt,name=offer_id,json=offerId,proto3" json:"offer_id,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *CreateOfferResponse) Reset() {
	*x = CreateOfferResponse{}
	mi := &file_careeria_hiring_v1_offer_service_proto_msgTypes[1]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *CreateOfferResponse) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*CreateOfferResponse) ProtoMessage() {}

func (x *CreateOfferResponse) ProtoReflect() protoreflect.Message {
	mi := &file_careeria_hiring_v1_offer_service_proto_msgTypes[1]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*CreateOfferResponse) Descriptor() ([]byte, []int) {
	return file_careeria_hiring_v1_offer_service_proto_rawDescGZIP(), []int{1}
}

func (x *CreateOfferResponse) GetOfferId() string {
	if x != nil {
		return x.OfferId
	}
	return ""
}

type SendOfferRequest struct {
	state           protoimpl.MessageState `protogen:"open.v1"`
	OfferId         string                 `protobuf:"bytes,1,opt,name=offer_id,json=offerId,proto3" json:"offer_id,omitempty"`
	ExpectedVersion int64                  `protobuf:"varint,2,opt,name=expected_version,json=expectedVersion,proto3" json:"expected_version,omitempty"`
	unknownFields   protoimpl.UnknownFields
	sizeCache       protoimpl.SizeCache
}

func (x *SendOfferRequest) Reset() {
	*x = SendOfferRequest{}
	mi := &file_careeria_hiring_v1_offer_service_proto_msgTypes[2]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *SendOfferRequest) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*SendOfferRequest) ProtoMessage() {}

func (x *SendOfferRequest) ProtoReflect() protoreflect.Message {
	mi := &file_careeria_hiring_v1_offer_service_proto_msgTypes[2]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*SendOfferRequest) Descriptor() ([]byte, []int) {
	return file_careeria_hiring_v1_offer_service_proto_rawDescGZIP(), []int{2}
}

func (x *SendOfferRequest) GetOfferId() string {
	if x != nil {
		return x.OfferId
	}
	return ""
}

func (x *SendOfferRequest) GetExpectedVersion() int64 {
	if x != nil {
		return x.ExpectedVersion
	}
	return 0
}

type SendOfferResponse struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *SendOfferResponse) Reset() {
	*x = SendOfferResponse{}
	mi := &file_careeria_hiring_v1_offer_service_proto_msgTypes[3]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *SendOfferResponse) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*SendOfferResponse) ProtoMessage() {}

func (x *SendOfferResponse) ProtoReflect() protoreflect.Message {
	mi := &file_careeria_hiring_v1_offer_service_proto_msgTypes[3]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*SendOfferResponse) Descriptor() ([]byte, []int) {
	return file_careeria_hiring_v1_offer_service_proto_rawDescGZIP(), []int{3}
}

type AcceptOfferRequest struct {
	state                      protoimpl.MessageState `protogen:"open.v1"`
	OfferId                    string                 `protobuf:"bytes,1,opt,name=offer_id,json=offerId,proto3" json:"offer_id,omitempty"`
	ExpectedVersion            int64                  `protobuf:"varint,2,opt,name=expected_version,json=expectedVersion,proto3" json:"expected_version,omitempty"`
	ExpectedApplicationVersion int64                  `protobuf:"varint,3,opt,name=expected_application_version,json=expectedApplicationVersion,proto3" json:"expected_application_version,omitempty"`
	unknownFields              protoimpl.UnknownFields
	sizeCache                  protoimpl.SizeCache
}

func (x *AcceptOfferRequest) Reset() {
	*x = AcceptOfferRequest{}
	mi := &file_careeria_hiring_v1_offer_service_proto_msgTypes[4]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *AcceptOfferRequest) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*AcceptOfferRequest) ProtoMessage() {}

func (x *AcceptOfferRequest) ProtoReflect() protoreflect.Message {
	mi := &file_careeria_hiring_v1_offer_service_proto_msgTypes[4]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*AcceptOfferRequest) Descriptor() ([]byte, []int) {
	return file_careeria_hiring_v1_offer_service_proto_rawDescGZIP(), []int{4}
}

func (x *AcceptOfferRequest) GetOfferId() string {
	if x != nil {
		return x.OfferId
	}
	return ""
}

func (x *AcceptOfferRequest) GetExpectedVersion() int64 {
	if x != nil {
		return x.ExpectedVersion
	}
	return 0
}

func (x *AcceptOfferRequest) GetExpectedApplicationVersion() int64 {
	if x != nil {
		return x.ExpectedApplicationVersion
	}
	return 0
}

type AcceptOfferResponse struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *AcceptOfferResponse) Reset() {
	*x = AcceptOfferResponse{}
	mi := &file_careeria_hiring_v1_offer_service_proto_msgTypes[5]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *AcceptOfferResponse) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*AcceptOfferResponse) ProtoMessage() {}

func (x *AcceptOfferResponse) ProtoReflect() protoreflect.Message {
	mi := &file_careeria_hiring_v1_offer_service_proto_msgTypes[5]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*AcceptOfferResponse) Descriptor() ([]byte, []int) {
	return file_careeria_hiring_v1_offer_service_proto_rawDescGZIP(), []int{5}
}

type DeclineOfferRequest struct {
	state                      protoimpl.MessageState `protogen:"open.v1"`
	OfferId                    string                 `protobuf:"bytes,1,opt,name=offer_id,json=offerId,proto3" json:"offer_id,omitempty"`
	ExpectedVersion            int64                  `protobuf:"varint,2,opt,name=expected_version,json=expectedVersion,proto3" json:"expected_version,omitempty"`
	ExpectedApplicationVersion int64                  `protobuf:"varint,3,opt,name=expected_application_version,json=expectedApplicationVersion,proto3" json:"expected_application_version,omitempty"`
	Reason                     string                 `protobuf:"bytes,4,opt,name=reason,proto3" json:"reason,omitempty"`
	unknownFields              protoimpl.UnknownFields
	sizeCache                  protoimpl.SizeCache
}

func (x *DeclineOfferRequest) Reset() {
	*x = DeclineOfferRequest{}
	mi := &file_careeria_hiring_v1_offer_service_proto_msgTypes[6]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *DeclineOfferRequest) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*DeclineOfferRequest) ProtoMessage() {}

func (x *DeclineOfferRequest) ProtoReflect() protoreflect.Message {
	mi := &file_careeria_hiring_v1_offer_service_proto_msgTypes[6]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*DeclineOfferRequest) Descriptor() ([]byte, []int) {
	return file_careeria_hiring_v1_offer_service_proto_rawDescGZIP(), []int{6}
}

func (x *DeclineOfferRequest) GetOfferId() string {
	if x != nil {
		return x.OfferId
	}
	return ""
}

func (x *DeclineOfferRequest) GetExpectedVersion() int64 {
	if x != nil {
		return x.ExpectedVersion
	}
	return 0
}

func (x *DeclineOfferRequest) GetExpectedApplicationVersion() int64 {
	if x != nil {
		return x.ExpectedApplicationVersion
	}
	return 0
}

func (x *DeclineOfferRequest) GetReason() string {
	if x != nil {
		return x.Reason
	}
	return ""
}

type DeclineOfferResponse struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *DeclineOfferResponse) Reset() {
	*x = DeclineOfferResponse{}
	mi := &file_careeria_hiring_v1_offer_service_proto_msgTypes[7]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *DeclineOfferResponse) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*DeclineOfferResponse) ProtoMessage() {}

func (x *DeclineOfferResponse) ProtoReflect() protoreflect.Message {
	mi := &file_careeria_hiring_v1_offer_service_proto_msgTypes[7]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*DeclineOfferResponse) Descriptor() ([]byte, []int) {
	return file_careeria_hiring_v1_offer_service_proto_rawDescGZIP(), []int{7}
}

type RevokeOfferRequest struct {
	state                      protoimpl.MessageState `protogen:"open.v1"`
	OfferId                    string                 `protobuf:"bytes,1,opt,name=offer_id,json=offerId,proto3" json:"offer_id,omitempty"`
	ExpectedVersion            int64                  `protobuf:"varint,2,opt,name=expected_version,json=expectedVersion,proto3" json:"expected_version,omitempty"`
	ExpectedApplicationVersion int64                  `protobuf:"varint,3,opt,name=expected_application_version,json=expectedApplicationVersion,proto3" json:"expected_application_version,omitempty"`
	Reason                     string                 `protobuf:"bytes,4,opt,name=reason,proto3" json:"reason,omitempty"`
	unknownFields              protoimpl.UnknownFields
	sizeCache                  protoimpl.SizeCache
}

func (x *RevokeOfferRequest) Reset() {
	*x = RevokeOfferRequest{}
	mi := &file_careeria_hiring_v1_offer_service_proto_msgTypes[8]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *RevokeOfferRequest) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*RevokeOfferRequest) ProtoMessage() {}

func (x *RevokeOfferRequest) ProtoReflect() protoreflect.Message {
	mi := &file_careeria_hiring_v1_offer_service_proto_msgTypes[8]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*RevokeOfferRequest) Descriptor() ([]byte, []int) {
	return file_careeria_hiring_v1_offer_service_proto_rawDescGZIP(), []int{8}
}

func (x *RevokeOfferRequest) GetOfferId() string {
	if x != nil {
		return x.OfferId
	}
	return ""
}

func (x *RevokeOfferRequest) GetExpectedVersion() int64 {
	if x != nil {
		return x.ExpectedVersion
	}
	return 0
}

func (x *RevokeOfferRequest) GetExpectedApplicationVersion() int64 {
	if x != nil {
		return x.ExpectedApplicationVersion
	}
	return 0
}

func (x *RevokeOfferRequest) GetReason() string {
	if x != nil {
		return x.Reason
	}
	return ""
}

type RevokeOfferResponse struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *RevokeOfferResponse) Reset() {
	*x = RevokeOfferResponse{}
	mi := &file_careeria_hiring_v1_offer_service_proto_msgTypes[9]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *RevokeOfferResponse) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*RevokeOfferResponse) ProtoMessage() {}

func (x *RevokeOfferResponse) ProtoReflect() protoreflect.Message {
	mi := &file_careeria_hiring_v1_offer_service_proto_msgTypes[9]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*RevokeOfferResponse) Descriptor() ([]byte, []int) {
	return file_careeria_hiring_v1_offer_service_proto_rawDescGZIP(), []int{9}
}

type GetOfferRequest struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	OfferId       string                 `protobuf:"bytes,1,opt,name=offer_id,json=offerId,proto3" json:"offer_id,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *GetOfferRequest) Reset() {
	*x = GetOfferRequest{}
	mi := &file_careeria_hiring_v1_offer_service_proto_msgTypes[10]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *GetOfferRequest) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*GetOfferRequest) ProtoMessage() {}

func (x *GetOfferRequest) ProtoReflect() protoreflect.Message {
	mi := &file_careeria_hiring_v1_offer_service_proto_msgTypes[10]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*GetOfferRequest) Descriptor() ([]byte, []int) {
	return file_careeria_hiring_v1_offer_service_proto_rawDescGZIP(), []int{10}
}

func (x *GetOfferRequest) GetOfferId() string {
	if x != nil {
		return x.OfferId
	}
	return ""
}

type GetOfferResponse struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	Offer         *Offer                 `protobuf:"bytes,1,opt,name=offer,proto3" json:"offer,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *GetOfferResponse) Reset() {
	*x = GetOfferResponse{}
	mi := &file_careeria_hiring_v1_offer_service_proto_msgTypes[11]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *GetOfferResponse) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*GetOfferResponse) ProtoMessage() {}

func (x *GetOfferResponse) ProtoReflect() protoreflect.Message {
	mi := &file_careeria_hiring_v1_offer_service_proto_msgTypes[11]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*GetOfferResponse) Descriptor() ([]byte, []int) {
	return file_careeria_hiring_v1_offer_service_proto_rawDescGZIP(), []int{11}
}

func (x *GetOfferResponse) GetOffer() *Offer {
	if x != nil {
		return x.Offer
	}
	return nil
}

type GetOfferByApplicationRequest struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	ApplicationId string                 `protobuf:"bytes,1,opt,name=application_id,json=applicationId,proto3" json:"application_id,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *GetOfferByApplicationRequest) Reset() {
	*x = GetOfferByApplicationRequest{}
	mi := &file_careeria_hiring_v1_offer_service_proto_msgTypes[12]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *GetOfferByApplicationRequest) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*GetOfferByApplicationRequest) ProtoMessage() {}

func (x *GetOfferByApplicationRequest) ProtoReflect() protoreflect.Message {
	mi := &file_careeria_hiring_v1_offer_service_proto_msgTypes[12]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*GetOfferByApplicationRequest) Descriptor() ([]byte, []int) {
	return file_careeria_hiring_v1_offer_service_proto_rawDescGZIP(), []int{12}
}

func (x *GetOfferByApplicationRequest) GetApplicationId() string {
	if x != nil {
		return x.ApplicationId
	}
	return ""
}

type GetOfferByApplicationResponse struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	Offer         *Offer                 `protobuf:"bytes,1,opt,name=offer,proto3" json:"offer,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *GetOfferByApplicationResponse) Reset() {
	*x = GetOfferByApplicationResponse{}
	mi := &file_careeria_hiring_v1_offer_service_proto_msgTypes[13]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *GetOfferByApplicationResponse) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*GetOfferByApplicationResponse) ProtoMessage() {}

func (x *GetOfferByApplicationResponse) ProtoReflect() protoreflect.Message {
	mi := &file_careeria_hiring_v1_offer_service_proto_msgTypes[13]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*GetOfferByApplicationResponse) Descriptor() ([]byte, []int) {
	return file_careeria_hiring_v1_offer_service_proto_rawDescGZIP(), []int{13}
}

func (x *GetOfferByApplicationResponse) GetOffer() *Offer {
	if x != nil {
		return x.Offer
	}
	return nil
}

var File_careeria_hiring_v1_offer_service_proto protoreflect.FileDescriptor

const file_careeria_hiring_v1_offer_service_proto_rawDesc = "" +
	"\n" +
	"&careeria/hiring/v1/offer_service.proto\x12\x12careeria.hiring.v1\x1a%authentication/policy/v1/policy.proto\x1a\x1fcareeria/hiring/v1/hiring.proto\x1a\x1cgoogle/api/annotations.proto\x1a\x1fgoogle/api/field_behavior.proto\x1a\x1fgoogle/protobuf/timestamp.proto\x1a.protoc-gen-openapiv2/options/annotations.proto\x1a\x17validate/validate.proto\"\xe2\x02\n" +
	"\x12CreateOfferRequest\x122\n" +
	"\x0eapplication_id\x18\x01 \x01(\tB\v\xe0A\x02\xfaB\x05r\x03\xb0\x01\x01R\rapplicationId\x12L\n" +
	"\x1cexpected_application_version\x18\x02 \x01(\x03B\n" +
	"\xe0A\x02\xfaB\x04\"\x02 \x00R\x1aexpectedApplicationVersion\x12.\n" +
	"\fcompensation\x18\x03 \x01(\x03B\n" +
	"\xe0A\x02\xfaB\x04\"\x02 \x00R\fcompensation\x120\n" +
	"\bcurrency\x18\x04 \x01(\tB\x14\xe0A\x02\xfaB\x0er\f2\n" +
	"^[A-Z]{3}$R\bcurrency\x12 \n" +
	"\x05grade\x18\x05 \x01(\tB\n" +
	"\xe0A\x02\xfaB\x04r\x02\x10\x01R\x05grade\x12F\n" +
	"\n" +
	"expires_at\x18\x06 \x01(\v2\x1a.google.protobuf.TimestampB\v\xe0A\x02\xfaB\x05\xb2\x01\x02\b\x01R\texpiresAt\"0\n" +
	"\x13CreateOfferResponse\x12\x19\n" +
	"\boffer_id\x18\x01 \x01(\tR\aofferId\"q\n" +
	"\x10SendOfferRequest\x12&\n" +
	"\boffer_id\x18\x01 \x01(\tB\v\xe0A\x02\xfaB\x05r\x03\xb0\x01\x01R\aofferId\x125\n" +
	"\x10expected_version\x18\x02 \x01(\x03B\n" +
	"\xe0A\x02\xfaB\x04\"\x02 \x00R\x0fexpectedVersion\"\x13\n" +
	"\x11SendOfferResponse\"\xc1\x01\n" +
	"\x12AcceptOfferRequest\x12&\n" +
	"\boffer_id\x18\x01 \x01(\tB\v\xe0A\x02\xfaB\x05r\x03\xb0\x01\x01R\aofferId\x125\n" +
	"\x10expected_version\x18\x02 \x01(\x03B\n" +
	"\xe0A\x02\xfaB\x04\"\x02 \x00R\x0fexpectedVersion\x12L\n" +
	"\x1cexpected_application_version\x18\x03 \x01(\x03B\n" +
	"\xe0A\x02\xfaB\x04\"\x02 \x00R\x1aexpectedApplicationVersion\"\x15\n" +
	"\x13AcceptOfferResponse\"\xda\x01\n" +
	"\x13DeclineOfferRequest\x12&\n" +
	"\boffer_id\x18\x01 \x01(\tB\v\xe0A\x02\xfaB\x05r\x03\xb0\x01\x01R\aofferId\x125\n" +
	"\x10expected_version\x18\x02 \x01(\x03B\n" +
	"\xe0A\x02\xfaB\x04\"\x02 \x00R\x0fexpectedVersion\x12L\n" +
	"\x1cexpected_application_version\x18\x03 \x01(\x03B\n" +
	"\xe0A\x02\xfaB\x04\"\x02 \x00R\x1aexpectedApplicationVersion\x12\x16\n" +
	"\x06reason\x18\x04 \x01(\tR\x06reason\"\x16\n" +
	"\x14DeclineOfferResponse\"\xd9\x01\n" +
	"\x12RevokeOfferRequest\x12&\n" +
	"\boffer_id\x18\x01 \x01(\tB\v\xe0A\x02\xfaB\x05r\x03\xb0\x01\x01R\aofferId\x125\n" +
	"\x10expected_version\x18\x02 \x01(\x03B\n" +
	"\xe0A\x02\xfaB\x04\"\x02 \x00R\x0fexpectedVersion\x12L\n" +
	"\x1cexpected_application_version\x18\x03 \x01(\x03B\n" +
	"\xe0A\x02\xfaB\x04\"\x02 \x00R\x1aexpectedApplicationVersion\x12\x16\n" +
	"\x06reason\x18\x04 \x01(\tR\x06reason\"\x15\n" +
	"\x13RevokeOfferResponse\"9\n" +
	"\x0fGetOfferRequest\x12&\n" +
	"\boffer_id\x18\x01 \x01(\tB\v\xe0A\x02\xfaB\x05r\x03\xb0\x01\x01R\aofferId\"C\n" +
	"\x10GetOfferResponse\x12/\n" +
	"\x05offer\x18\x01 \x01(\v2\x19.careeria.hiring.v1.OfferR\x05offer\"R\n" +
	"\x1cGetOfferByApplicationRequest\x122\n" +
	"\x0eapplication_id\x18\x01 \x01(\tB\v\xe0A\x02\xfaB\x05r\x03\xb0\x01\x01R\rapplicationId\"P\n" +
	"\x1dGetOfferByApplicationResponse\x12/\n" +
	"\x05offer\x18\x01 \x01(\v2\x19.careeria.hiring.v1.OfferR\x05offer2\xac\x12\n" +
	"\fOfferService\x12\xe3\x02\n" +
	"\vCreateOffer\x12&.careeria.hiring.v1.CreateOfferRequest\x1a'.careeria.hiring.v1.CreateOfferResponse\"\x82\x02\x92A\xbc\x01\n" +
	"\fHiring Offer\x12\x19Создать оффер\x1a~Создаёт черновик оффера и переводит отклик в этап подготовки оффера.*\x11HiringCreateOffer\x88\xb5\x18\x01\x82\xd3\xe4\x93\x028:\x01*\"3/api/v1/hiring/applications/{application_id}/offers\x12\xb8\x02\n" +
	"\tSendOffer\x12$.careeria.hiring.v1.SendOfferRequest\x1a%.careeria.hiring.v1.SendOfferResponse\"\xdd\x01\x92A\xa5\x01\n" +
	"\fHiring Offer\x12\x1dОтправить оффер\x1aeПроверяет интервью, feedback, состояние и срок предложения.*\x0fHiringSendOffer\x88\xb5\x18\x01\x82\xd3\xe4\x93\x02*:\x01*\"%/api/v1/hiring/offers/{offer_id}/send\x12\xd5\x02\n" +
	"\vAcceptOffer\x12&.careeria.hiring.v1.AcceptOfferRequest\x1a'.careeria.hiring.v1.AcceptOfferResponse\"\xf4\x01\x92A\xba\x01\n" +
	"\fHiring Offer\x12\x19Принять оффер\x1a|Атомарно фиксирует принятие непросроченного оффера и этап отклика.*\x11HiringAcceptOffer\x88\xb5\x18\x01\x82\xd3\xe4\x93\x02,:\x01*\"'/api/v1/hiring/offers/{offer_id}/accept\x12\xc5\x02\n" +
	"\fDeclineOffer\x12'.careeria.hiring.v1.DeclineOfferRequest\x1a(.careeria.hiring.v1.DeclineOfferResponse\"\xe1\x01\x92A\xa6\x01\n" +
	"\fHiring Offer\x12\x1dОтклонить оффер\x1acОтклоняет предложение и возвращает отклик к интервью.*\x12HiringDeclineOffer\x88\xb5\x18\x01\x82\xd3\xe4\x93\x02-:\x01*\"(/api/v1/hiring/offers/{offer_id}/decline\x12\xbc\x02\n" +
	"\vRevokeOffer\x12&.careeria.hiring.v1.RevokeOfferRequest\x1a'.careeria.hiring.v1.RevokeOfferResponse\"\xdb\x01\x92A\xa1\x01\n" +
	"\fHiring Offer\x12\x1bОтозвать оффер\x1aaОтзывает предложение и возвращает отклик к интервью.*\x11HiringRevokeOffer\x88\xb5\x18\x01\x82\xd3\xe4\x93\x02,:\x01*\"'/api/v1/hiring/offers/{offer_id}/revoke\x12\x83\x02\n" +
	"\bGetOffer\x12#.careeria.hiring.v1.GetOfferRequest\x1a$.careeria.hiring.v1.GetOfferResponse\"\xab\x01\x92A|\n" +
	"\fHiring Offer\x12\x1bПолучить оффер\x1a?Возвращает доступное предложение.*\x0eHiringGetOffer\x88\xb5\x18\x01\x82\xd3\xe4\x93\x02\"\x12 /api/v1/hiring/offers/{offer_id}\x12\x95\x03\n" +
	"\x15GetOfferByApplication\x120.careeria.hiring.v1.GetOfferByApplicationRequest\x1a1.careeria.hiring.v1.GetOfferByApplicationResponse\"\x96\x02\x92A\xd4\x01\n" +
	"\fHiring Offer\x12=Получить последний оффер отклика\x1ahВозвращает последнее предложение по доступному отклику.*\x1bHiringGetOfferByApplication\x88\xb5\x18\x01\x82\xd3\xe4\x93\x024\x122/api/v1/hiring/applications/{application_id}/offerBHZFgithub.com/krackl1n/careeria/contracts/gen/careeria/hiring/v1;hiringv1b\x06proto3"

var (
	file_careeria_hiring_v1_offer_service_proto_rawDescOnce sync.Once
	file_careeria_hiring_v1_offer_service_proto_rawDescData []byte
)

func file_careeria_hiring_v1_offer_service_proto_rawDescGZIP() []byte {
	file_careeria_hiring_v1_offer_service_proto_rawDescOnce.Do(func() {
		file_careeria_hiring_v1_offer_service_proto_rawDescData = protoimpl.X.CompressGZIP(unsafe.Slice(unsafe.StringData(file_careeria_hiring_v1_offer_service_proto_rawDesc), len(file_careeria_hiring_v1_offer_service_proto_rawDesc)))
	})
	return file_careeria_hiring_v1_offer_service_proto_rawDescData
}

var file_careeria_hiring_v1_offer_service_proto_msgTypes = make([]protoimpl.MessageInfo, 14)
var file_careeria_hiring_v1_offer_service_proto_goTypes = []any{
	(*CreateOfferRequest)(nil),
	(*CreateOfferResponse)(nil),
	(*SendOfferRequest)(nil),
	(*SendOfferResponse)(nil),
	(*AcceptOfferRequest)(nil),
	(*AcceptOfferResponse)(nil),
	(*DeclineOfferRequest)(nil),
	(*DeclineOfferResponse)(nil),
	(*RevokeOfferRequest)(nil),
	(*RevokeOfferResponse)(nil),
	(*GetOfferRequest)(nil),
	(*GetOfferResponse)(nil),
	(*GetOfferByApplicationRequest)(nil),
	(*GetOfferByApplicationResponse)(nil),
	(*timestamppb.Timestamp)(nil),
	(*Offer)(nil),
}
var file_careeria_hiring_v1_offer_service_proto_depIdxs = []int32{
	14,
	15,
	15,
	0,
	2,
	4,
	6,
	8,
	10,
	12,
	1,
	3,
	5,
	7,
	9,
	11,
	13,
	10,
	3,
	3,
	3,
	0,
}

func init() { file_careeria_hiring_v1_offer_service_proto_init() }
func file_careeria_hiring_v1_offer_service_proto_init() {
	if File_careeria_hiring_v1_offer_service_proto != nil {
		return
	}
	file_careeria_hiring_v1_hiring_proto_init()
	type x struct{}
	out := protoimpl.TypeBuilder{
		File: protoimpl.DescBuilder{
			GoPackagePath: reflect.TypeOf(x{}).PkgPath(),
			RawDescriptor: unsafe.Slice(unsafe.StringData(file_careeria_hiring_v1_offer_service_proto_rawDesc), len(file_careeria_hiring_v1_offer_service_proto_rawDesc)),
			NumEnums:      0,
			NumMessages:   14,
			NumExtensions: 0,
			NumServices:   1,
		},
		GoTypes:           file_careeria_hiring_v1_offer_service_proto_goTypes,
		DependencyIndexes: file_careeria_hiring_v1_offer_service_proto_depIdxs,
		MessageInfos:      file_careeria_hiring_v1_offer_service_proto_msgTypes,
	}.Build()
	File_careeria_hiring_v1_offer_service_proto = out.File
	file_careeria_hiring_v1_offer_service_proto_goTypes = nil
	file_careeria_hiring_v1_offer_service_proto_depIdxs = nil
}
