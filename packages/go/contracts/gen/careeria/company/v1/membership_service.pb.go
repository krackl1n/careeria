// Code generated. DO NOT EDIT.

package companyv1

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

type InviteMemberRequest struct {
	state                  protoimpl.MessageState `protogen:"open.v1"`
	CompanyId              string                 `protobuf:"bytes,1,opt,name=company_id,json=companyId,proto3" json:"company_id,omitempty"`
	ExpectedCompanyVersion int64                  `protobuf:"varint,2,opt,name=expected_company_version,json=expectedCompanyVersion,proto3" json:"expected_company_version,omitempty"`
	CreateRequestId        string                 `protobuf:"bytes,3,opt,name=create_request_id,json=createRequestId,proto3" json:"create_request_id,omitempty"`
	InviteeIdentityId      string                 `protobuf:"bytes,4,opt,name=invitee_identity_id,json=inviteeIdentityId,proto3" json:"invitee_identity_id,omitempty"`
	ProposedRole           MemberRole             `protobuf:"varint,5,opt,name=proposed_role,json=proposedRole,proto3,enum=careeria.company.v1.MemberRole" json:"proposed_role,omitempty"`
	ExpiresAt              *timestamppb.Timestamp `protobuf:"bytes,6,opt,name=expires_at,json=expiresAt,proto3" json:"expires_at,omitempty"`
	unknownFields          protoimpl.UnknownFields
	sizeCache              protoimpl.SizeCache
}

func (x *InviteMemberRequest) Reset() {
	*x = InviteMemberRequest{}
	mi := &file_careeria_company_v1_membership_service_proto_msgTypes[0]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *InviteMemberRequest) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*InviteMemberRequest) ProtoMessage() {}

func (x *InviteMemberRequest) ProtoReflect() protoreflect.Message {
	mi := &file_careeria_company_v1_membership_service_proto_msgTypes[0]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*InviteMemberRequest) Descriptor() ([]byte, []int) {
	return file_careeria_company_v1_membership_service_proto_rawDescGZIP(), []int{0}
}

func (x *InviteMemberRequest) GetCompanyId() string {
	if x != nil {
		return x.CompanyId
	}
	return ""
}

func (x *InviteMemberRequest) GetExpectedCompanyVersion() int64 {
	if x != nil {
		return x.ExpectedCompanyVersion
	}
	return 0
}

func (x *InviteMemberRequest) GetCreateRequestId() string {
	if x != nil {
		return x.CreateRequestId
	}
	return ""
}

func (x *InviteMemberRequest) GetInviteeIdentityId() string {
	if x != nil {
		return x.InviteeIdentityId
	}
	return ""
}

func (x *InviteMemberRequest) GetProposedRole() MemberRole {
	if x != nil {
		return x.ProposedRole
	}
	return MemberRole_MEMBER_ROLE_UNSPECIFIED
}

func (x *InviteMemberRequest) GetExpiresAt() *timestamppb.Timestamp {
	if x != nil {
		return x.ExpiresAt
	}
	return nil
}

type InviteMemberResponse struct {
	state          protoimpl.MessageState `protogen:"open.v1"`
	Invitation     *Invitation            `protobuf:"bytes,1,opt,name=invitation,proto3" json:"invitation,omitempty"`
	CompanyVersion int64                  `protobuf:"varint,2,opt,name=company_version,json=companyVersion,proto3" json:"company_version,omitempty"`
	unknownFields  protoimpl.UnknownFields
	sizeCache      protoimpl.SizeCache
}

func (x *InviteMemberResponse) Reset() {
	*x = InviteMemberResponse{}
	mi := &file_careeria_company_v1_membership_service_proto_msgTypes[1]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *InviteMemberResponse) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*InviteMemberResponse) ProtoMessage() {}

func (x *InviteMemberResponse) ProtoReflect() protoreflect.Message {
	mi := &file_careeria_company_v1_membership_service_proto_msgTypes[1]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*InviteMemberResponse) Descriptor() ([]byte, []int) {
	return file_careeria_company_v1_membership_service_proto_rawDescGZIP(), []int{1}
}

func (x *InviteMemberResponse) GetInvitation() *Invitation {
	if x != nil {
		return x.Invitation
	}
	return nil
}

func (x *InviteMemberResponse) GetCompanyVersion() int64 {
	if x != nil {
		return x.CompanyVersion
	}
	return 0
}

type GetInvitationRequest struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	CompanyId     string                 `protobuf:"bytes,1,opt,name=company_id,json=companyId,proto3" json:"company_id,omitempty"`
	InvitationId  string                 `protobuf:"bytes,2,opt,name=invitation_id,json=invitationId,proto3" json:"invitation_id,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *GetInvitationRequest) Reset() {
	*x = GetInvitationRequest{}
	mi := &file_careeria_company_v1_membership_service_proto_msgTypes[2]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *GetInvitationRequest) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*GetInvitationRequest) ProtoMessage() {}

func (x *GetInvitationRequest) ProtoReflect() protoreflect.Message {
	mi := &file_careeria_company_v1_membership_service_proto_msgTypes[2]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*GetInvitationRequest) Descriptor() ([]byte, []int) {
	return file_careeria_company_v1_membership_service_proto_rawDescGZIP(), []int{2}
}

func (x *GetInvitationRequest) GetCompanyId() string {
	if x != nil {
		return x.CompanyId
	}
	return ""
}

func (x *GetInvitationRequest) GetInvitationId() string {
	if x != nil {
		return x.InvitationId
	}
	return ""
}

type GetInvitationResponse struct {
	state          protoimpl.MessageState `protogen:"open.v1"`
	Invitation     *Invitation            `protobuf:"bytes,1,opt,name=invitation,proto3" json:"invitation,omitempty"`
	CompanyVersion int64                  `protobuf:"varint,2,opt,name=company_version,json=companyVersion,proto3" json:"company_version,omitempty"`
	unknownFields  protoimpl.UnknownFields
	sizeCache      protoimpl.SizeCache
}

func (x *GetInvitationResponse) Reset() {
	*x = GetInvitationResponse{}
	mi := &file_careeria_company_v1_membership_service_proto_msgTypes[3]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *GetInvitationResponse) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*GetInvitationResponse) ProtoMessage() {}

func (x *GetInvitationResponse) ProtoReflect() protoreflect.Message {
	mi := &file_careeria_company_v1_membership_service_proto_msgTypes[3]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*GetInvitationResponse) Descriptor() ([]byte, []int) {
	return file_careeria_company_v1_membership_service_proto_rawDescGZIP(), []int{3}
}

func (x *GetInvitationResponse) GetInvitation() *Invitation {
	if x != nil {
		return x.Invitation
	}
	return nil
}

func (x *GetInvitationResponse) GetCompanyVersion() int64 {
	if x != nil {
		return x.CompanyVersion
	}
	return 0
}

type RevokeInvitationRequest struct {
	state                  protoimpl.MessageState `protogen:"open.v1"`
	CompanyId              string                 `protobuf:"bytes,1,opt,name=company_id,json=companyId,proto3" json:"company_id,omitempty"`
	InvitationId           string                 `protobuf:"bytes,2,opt,name=invitation_id,json=invitationId,proto3" json:"invitation_id,omitempty"`
	ExpectedCompanyVersion int64                  `protobuf:"varint,3,opt,name=expected_company_version,json=expectedCompanyVersion,proto3" json:"expected_company_version,omitempty"`
	ExpectedVersion        int64                  `protobuf:"varint,4,opt,name=expected_version,json=expectedVersion,proto3" json:"expected_version,omitempty"`
	unknownFields          protoimpl.UnknownFields
	sizeCache              protoimpl.SizeCache
}

func (x *RevokeInvitationRequest) Reset() {
	*x = RevokeInvitationRequest{}
	mi := &file_careeria_company_v1_membership_service_proto_msgTypes[4]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *RevokeInvitationRequest) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*RevokeInvitationRequest) ProtoMessage() {}

func (x *RevokeInvitationRequest) ProtoReflect() protoreflect.Message {
	mi := &file_careeria_company_v1_membership_service_proto_msgTypes[4]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*RevokeInvitationRequest) Descriptor() ([]byte, []int) {
	return file_careeria_company_v1_membership_service_proto_rawDescGZIP(), []int{4}
}

func (x *RevokeInvitationRequest) GetCompanyId() string {
	if x != nil {
		return x.CompanyId
	}
	return ""
}

func (x *RevokeInvitationRequest) GetInvitationId() string {
	if x != nil {
		return x.InvitationId
	}
	return ""
}

func (x *RevokeInvitationRequest) GetExpectedCompanyVersion() int64 {
	if x != nil {
		return x.ExpectedCompanyVersion
	}
	return 0
}

func (x *RevokeInvitationRequest) GetExpectedVersion() int64 {
	if x != nil {
		return x.ExpectedVersion
	}
	return 0
}

type RevokeInvitationResponse struct {
	state          protoimpl.MessageState `protogen:"open.v1"`
	Invitation     *Invitation            `protobuf:"bytes,1,opt,name=invitation,proto3" json:"invitation,omitempty"`
	CompanyVersion int64                  `protobuf:"varint,2,opt,name=company_version,json=companyVersion,proto3" json:"company_version,omitempty"`
	unknownFields  protoimpl.UnknownFields
	sizeCache      protoimpl.SizeCache
}

func (x *RevokeInvitationResponse) Reset() {
	*x = RevokeInvitationResponse{}
	mi := &file_careeria_company_v1_membership_service_proto_msgTypes[5]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *RevokeInvitationResponse) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*RevokeInvitationResponse) ProtoMessage() {}

func (x *RevokeInvitationResponse) ProtoReflect() protoreflect.Message {
	mi := &file_careeria_company_v1_membership_service_proto_msgTypes[5]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*RevokeInvitationResponse) Descriptor() ([]byte, []int) {
	return file_careeria_company_v1_membership_service_proto_rawDescGZIP(), []int{5}
}

func (x *RevokeInvitationResponse) GetInvitation() *Invitation {
	if x != nil {
		return x.Invitation
	}
	return nil
}

func (x *RevokeInvitationResponse) GetCompanyVersion() int64 {
	if x != nil {
		return x.CompanyVersion
	}
	return 0
}

type AcceptInvitationRequest struct {
	state                  protoimpl.MessageState `protogen:"open.v1"`
	CompanyId              string                 `protobuf:"bytes,1,opt,name=company_id,json=companyId,proto3" json:"company_id,omitempty"`
	InvitationId           string                 `protobuf:"bytes,2,opt,name=invitation_id,json=invitationId,proto3" json:"invitation_id,omitempty"`
	ExpectedCompanyVersion int64                  `protobuf:"varint,3,opt,name=expected_company_version,json=expectedCompanyVersion,proto3" json:"expected_company_version,omitempty"`
	ExpectedVersion        int64                  `protobuf:"varint,4,opt,name=expected_version,json=expectedVersion,proto3" json:"expected_version,omitempty"`
	unknownFields          protoimpl.UnknownFields
	sizeCache              protoimpl.SizeCache
}

func (x *AcceptInvitationRequest) Reset() {
	*x = AcceptInvitationRequest{}
	mi := &file_careeria_company_v1_membership_service_proto_msgTypes[6]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *AcceptInvitationRequest) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*AcceptInvitationRequest) ProtoMessage() {}

func (x *AcceptInvitationRequest) ProtoReflect() protoreflect.Message {
	mi := &file_careeria_company_v1_membership_service_proto_msgTypes[6]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*AcceptInvitationRequest) Descriptor() ([]byte, []int) {
	return file_careeria_company_v1_membership_service_proto_rawDescGZIP(), []int{6}
}

func (x *AcceptInvitationRequest) GetCompanyId() string {
	if x != nil {
		return x.CompanyId
	}
	return ""
}

func (x *AcceptInvitationRequest) GetInvitationId() string {
	if x != nil {
		return x.InvitationId
	}
	return ""
}

func (x *AcceptInvitationRequest) GetExpectedCompanyVersion() int64 {
	if x != nil {
		return x.ExpectedCompanyVersion
	}
	return 0
}

func (x *AcceptInvitationRequest) GetExpectedVersion() int64 {
	if x != nil {
		return x.ExpectedVersion
	}
	return 0
}

type AcceptInvitationResponse struct {
	state          protoimpl.MessageState `protogen:"open.v1"`
	Invitation     *Invitation            `protobuf:"bytes,1,opt,name=invitation,proto3" json:"invitation,omitempty"`
	Member         *Member                `protobuf:"bytes,2,opt,name=member,proto3" json:"member,omitempty"`
	CompanyVersion int64                  `protobuf:"varint,3,opt,name=company_version,json=companyVersion,proto3" json:"company_version,omitempty"`
	unknownFields  protoimpl.UnknownFields
	sizeCache      protoimpl.SizeCache
}

func (x *AcceptInvitationResponse) Reset() {
	*x = AcceptInvitationResponse{}
	mi := &file_careeria_company_v1_membership_service_proto_msgTypes[7]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *AcceptInvitationResponse) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*AcceptInvitationResponse) ProtoMessage() {}

func (x *AcceptInvitationResponse) ProtoReflect() protoreflect.Message {
	mi := &file_careeria_company_v1_membership_service_proto_msgTypes[7]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*AcceptInvitationResponse) Descriptor() ([]byte, []int) {
	return file_careeria_company_v1_membership_service_proto_rawDescGZIP(), []int{7}
}

func (x *AcceptInvitationResponse) GetInvitation() *Invitation {
	if x != nil {
		return x.Invitation
	}
	return nil
}

func (x *AcceptInvitationResponse) GetMember() *Member {
	if x != nil {
		return x.Member
	}
	return nil
}

func (x *AcceptInvitationResponse) GetCompanyVersion() int64 {
	if x != nil {
		return x.CompanyVersion
	}
	return 0
}

type ChangeRoleRequest struct {
	state                  protoimpl.MessageState `protogen:"open.v1"`
	CompanyId              string                 `protobuf:"bytes,1,opt,name=company_id,json=companyId,proto3" json:"company_id,omitempty"`
	MemberId               string                 `protobuf:"bytes,2,opt,name=member_id,json=memberId,proto3" json:"member_id,omitempty"`
	ExpectedCompanyVersion int64                  `protobuf:"varint,3,opt,name=expected_company_version,json=expectedCompanyVersion,proto3" json:"expected_company_version,omitempty"`
	ExpectedVersion        int64                  `protobuf:"varint,4,opt,name=expected_version,json=expectedVersion,proto3" json:"expected_version,omitempty"`
	Role                   MemberRole             `protobuf:"varint,5,opt,name=role,proto3,enum=careeria.company.v1.MemberRole" json:"role,omitempty"`
	unknownFields          protoimpl.UnknownFields
	sizeCache              protoimpl.SizeCache
}

func (x *ChangeRoleRequest) Reset() {
	*x = ChangeRoleRequest{}
	mi := &file_careeria_company_v1_membership_service_proto_msgTypes[8]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *ChangeRoleRequest) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*ChangeRoleRequest) ProtoMessage() {}

func (x *ChangeRoleRequest) ProtoReflect() protoreflect.Message {
	mi := &file_careeria_company_v1_membership_service_proto_msgTypes[8]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*ChangeRoleRequest) Descriptor() ([]byte, []int) {
	return file_careeria_company_v1_membership_service_proto_rawDescGZIP(), []int{8}
}

func (x *ChangeRoleRequest) GetCompanyId() string {
	if x != nil {
		return x.CompanyId
	}
	return ""
}

func (x *ChangeRoleRequest) GetMemberId() string {
	if x != nil {
		return x.MemberId
	}
	return ""
}

func (x *ChangeRoleRequest) GetExpectedCompanyVersion() int64 {
	if x != nil {
		return x.ExpectedCompanyVersion
	}
	return 0
}

func (x *ChangeRoleRequest) GetExpectedVersion() int64 {
	if x != nil {
		return x.ExpectedVersion
	}
	return 0
}

func (x *ChangeRoleRequest) GetRole() MemberRole {
	if x != nil {
		return x.Role
	}
	return MemberRole_MEMBER_ROLE_UNSPECIFIED
}

type ChangeRoleResponse struct {
	state          protoimpl.MessageState `protogen:"open.v1"`
	Member         *Member                `protobuf:"bytes,1,opt,name=member,proto3" json:"member,omitempty"`
	CompanyVersion int64                  `protobuf:"varint,2,opt,name=company_version,json=companyVersion,proto3" json:"company_version,omitempty"`
	unknownFields  protoimpl.UnknownFields
	sizeCache      protoimpl.SizeCache
}

func (x *ChangeRoleResponse) Reset() {
	*x = ChangeRoleResponse{}
	mi := &file_careeria_company_v1_membership_service_proto_msgTypes[9]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *ChangeRoleResponse) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*ChangeRoleResponse) ProtoMessage() {}

func (x *ChangeRoleResponse) ProtoReflect() protoreflect.Message {
	mi := &file_careeria_company_v1_membership_service_proto_msgTypes[9]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*ChangeRoleResponse) Descriptor() ([]byte, []int) {
	return file_careeria_company_v1_membership_service_proto_rawDescGZIP(), []int{9}
}

func (x *ChangeRoleResponse) GetMember() *Member {
	if x != nil {
		return x.Member
	}
	return nil
}

func (x *ChangeRoleResponse) GetCompanyVersion() int64 {
	if x != nil {
		return x.CompanyVersion
	}
	return 0
}

type GrantOwnershipRequest struct {
	state                  protoimpl.MessageState `protogen:"open.v1"`
	CompanyId              string                 `protobuf:"bytes,1,opt,name=company_id,json=companyId,proto3" json:"company_id,omitempty"`
	MemberId               string                 `protobuf:"bytes,2,opt,name=member_id,json=memberId,proto3" json:"member_id,omitempty"`
	ExpectedCompanyVersion int64                  `protobuf:"varint,3,opt,name=expected_company_version,json=expectedCompanyVersion,proto3" json:"expected_company_version,omitempty"`
	ExpectedVersion        int64                  `protobuf:"varint,4,opt,name=expected_version,json=expectedVersion,proto3" json:"expected_version,omitempty"`
	unknownFields          protoimpl.UnknownFields
	sizeCache              protoimpl.SizeCache
}

func (x *GrantOwnershipRequest) Reset() {
	*x = GrantOwnershipRequest{}
	mi := &file_careeria_company_v1_membership_service_proto_msgTypes[10]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *GrantOwnershipRequest) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*GrantOwnershipRequest) ProtoMessage() {}

func (x *GrantOwnershipRequest) ProtoReflect() protoreflect.Message {
	mi := &file_careeria_company_v1_membership_service_proto_msgTypes[10]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*GrantOwnershipRequest) Descriptor() ([]byte, []int) {
	return file_careeria_company_v1_membership_service_proto_rawDescGZIP(), []int{10}
}

func (x *GrantOwnershipRequest) GetCompanyId() string {
	if x != nil {
		return x.CompanyId
	}
	return ""
}

func (x *GrantOwnershipRequest) GetMemberId() string {
	if x != nil {
		return x.MemberId
	}
	return ""
}

func (x *GrantOwnershipRequest) GetExpectedCompanyVersion() int64 {
	if x != nil {
		return x.ExpectedCompanyVersion
	}
	return 0
}

func (x *GrantOwnershipRequest) GetExpectedVersion() int64 {
	if x != nil {
		return x.ExpectedVersion
	}
	return 0
}

type GrantOwnershipResponse struct {
	state          protoimpl.MessageState `protogen:"open.v1"`
	Member         *Member                `protobuf:"bytes,1,opt,name=member,proto3" json:"member,omitempty"`
	CompanyVersion int64                  `protobuf:"varint,2,opt,name=company_version,json=companyVersion,proto3" json:"company_version,omitempty"`
	unknownFields  protoimpl.UnknownFields
	sizeCache      protoimpl.SizeCache
}

func (x *GrantOwnershipResponse) Reset() {
	*x = GrantOwnershipResponse{}
	mi := &file_careeria_company_v1_membership_service_proto_msgTypes[11]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *GrantOwnershipResponse) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*GrantOwnershipResponse) ProtoMessage() {}

func (x *GrantOwnershipResponse) ProtoReflect() protoreflect.Message {
	mi := &file_careeria_company_v1_membership_service_proto_msgTypes[11]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*GrantOwnershipResponse) Descriptor() ([]byte, []int) {
	return file_careeria_company_v1_membership_service_proto_rawDescGZIP(), []int{11}
}

func (x *GrantOwnershipResponse) GetMember() *Member {
	if x != nil {
		return x.Member
	}
	return nil
}

func (x *GrantOwnershipResponse) GetCompanyVersion() int64 {
	if x != nil {
		return x.CompanyVersion
	}
	return 0
}

type SuspendMemberRequest struct {
	state                  protoimpl.MessageState `protogen:"open.v1"`
	CompanyId              string                 `protobuf:"bytes,1,opt,name=company_id,json=companyId,proto3" json:"company_id,omitempty"`
	MemberId               string                 `protobuf:"bytes,2,opt,name=member_id,json=memberId,proto3" json:"member_id,omitempty"`
	ExpectedCompanyVersion int64                  `protobuf:"varint,3,opt,name=expected_company_version,json=expectedCompanyVersion,proto3" json:"expected_company_version,omitempty"`
	ExpectedVersion        int64                  `protobuf:"varint,4,opt,name=expected_version,json=expectedVersion,proto3" json:"expected_version,omitempty"`
	Reason                 string                 `protobuf:"bytes,5,opt,name=reason,proto3" json:"reason,omitempty"`
	unknownFields          protoimpl.UnknownFields
	sizeCache              protoimpl.SizeCache
}

func (x *SuspendMemberRequest) Reset() {
	*x = SuspendMemberRequest{}
	mi := &file_careeria_company_v1_membership_service_proto_msgTypes[12]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *SuspendMemberRequest) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*SuspendMemberRequest) ProtoMessage() {}

func (x *SuspendMemberRequest) ProtoReflect() protoreflect.Message {
	mi := &file_careeria_company_v1_membership_service_proto_msgTypes[12]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*SuspendMemberRequest) Descriptor() ([]byte, []int) {
	return file_careeria_company_v1_membership_service_proto_rawDescGZIP(), []int{12}
}

func (x *SuspendMemberRequest) GetCompanyId() string {
	if x != nil {
		return x.CompanyId
	}
	return ""
}

func (x *SuspendMemberRequest) GetMemberId() string {
	if x != nil {
		return x.MemberId
	}
	return ""
}

func (x *SuspendMemberRequest) GetExpectedCompanyVersion() int64 {
	if x != nil {
		return x.ExpectedCompanyVersion
	}
	return 0
}

func (x *SuspendMemberRequest) GetExpectedVersion() int64 {
	if x != nil {
		return x.ExpectedVersion
	}
	return 0
}

func (x *SuspendMemberRequest) GetReason() string {
	if x != nil {
		return x.Reason
	}
	return ""
}

type SuspendMemberResponse struct {
	state          protoimpl.MessageState `protogen:"open.v1"`
	Member         *Member                `protobuf:"bytes,1,opt,name=member,proto3" json:"member,omitempty"`
	CompanyVersion int64                  `protobuf:"varint,2,opt,name=company_version,json=companyVersion,proto3" json:"company_version,omitempty"`
	unknownFields  protoimpl.UnknownFields
	sizeCache      protoimpl.SizeCache
}

func (x *SuspendMemberResponse) Reset() {
	*x = SuspendMemberResponse{}
	mi := &file_careeria_company_v1_membership_service_proto_msgTypes[13]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *SuspendMemberResponse) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*SuspendMemberResponse) ProtoMessage() {}

func (x *SuspendMemberResponse) ProtoReflect() protoreflect.Message {
	mi := &file_careeria_company_v1_membership_service_proto_msgTypes[13]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*SuspendMemberResponse) Descriptor() ([]byte, []int) {
	return file_careeria_company_v1_membership_service_proto_rawDescGZIP(), []int{13}
}

func (x *SuspendMemberResponse) GetMember() *Member {
	if x != nil {
		return x.Member
	}
	return nil
}

func (x *SuspendMemberResponse) GetCompanyVersion() int64 {
	if x != nil {
		return x.CompanyVersion
	}
	return 0
}

type RestoreMemberRequest struct {
	state                  protoimpl.MessageState `protogen:"open.v1"`
	CompanyId              string                 `protobuf:"bytes,1,opt,name=company_id,json=companyId,proto3" json:"company_id,omitempty"`
	MemberId               string                 `protobuf:"bytes,2,opt,name=member_id,json=memberId,proto3" json:"member_id,omitempty"`
	ExpectedCompanyVersion int64                  `protobuf:"varint,3,opt,name=expected_company_version,json=expectedCompanyVersion,proto3" json:"expected_company_version,omitempty"`
	ExpectedVersion        int64                  `protobuf:"varint,4,opt,name=expected_version,json=expectedVersion,proto3" json:"expected_version,omitempty"`
	unknownFields          protoimpl.UnknownFields
	sizeCache              protoimpl.SizeCache
}

func (x *RestoreMemberRequest) Reset() {
	*x = RestoreMemberRequest{}
	mi := &file_careeria_company_v1_membership_service_proto_msgTypes[14]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *RestoreMemberRequest) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*RestoreMemberRequest) ProtoMessage() {}

func (x *RestoreMemberRequest) ProtoReflect() protoreflect.Message {
	mi := &file_careeria_company_v1_membership_service_proto_msgTypes[14]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*RestoreMemberRequest) Descriptor() ([]byte, []int) {
	return file_careeria_company_v1_membership_service_proto_rawDescGZIP(), []int{14}
}

func (x *RestoreMemberRequest) GetCompanyId() string {
	if x != nil {
		return x.CompanyId
	}
	return ""
}

func (x *RestoreMemberRequest) GetMemberId() string {
	if x != nil {
		return x.MemberId
	}
	return ""
}

func (x *RestoreMemberRequest) GetExpectedCompanyVersion() int64 {
	if x != nil {
		return x.ExpectedCompanyVersion
	}
	return 0
}

func (x *RestoreMemberRequest) GetExpectedVersion() int64 {
	if x != nil {
		return x.ExpectedVersion
	}
	return 0
}

type RestoreMemberResponse struct {
	state          protoimpl.MessageState `protogen:"open.v1"`
	Member         *Member                `protobuf:"bytes,1,opt,name=member,proto3" json:"member,omitempty"`
	CompanyVersion int64                  `protobuf:"varint,2,opt,name=company_version,json=companyVersion,proto3" json:"company_version,omitempty"`
	unknownFields  protoimpl.UnknownFields
	sizeCache      protoimpl.SizeCache
}

func (x *RestoreMemberResponse) Reset() {
	*x = RestoreMemberResponse{}
	mi := &file_careeria_company_v1_membership_service_proto_msgTypes[15]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *RestoreMemberResponse) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*RestoreMemberResponse) ProtoMessage() {}

func (x *RestoreMemberResponse) ProtoReflect() protoreflect.Message {
	mi := &file_careeria_company_v1_membership_service_proto_msgTypes[15]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*RestoreMemberResponse) Descriptor() ([]byte, []int) {
	return file_careeria_company_v1_membership_service_proto_rawDescGZIP(), []int{15}
}

func (x *RestoreMemberResponse) GetMember() *Member {
	if x != nil {
		return x.Member
	}
	return nil
}

func (x *RestoreMemberResponse) GetCompanyVersion() int64 {
	if x != nil {
		return x.CompanyVersion
	}
	return 0
}

type RemoveMemberRequest struct {
	state                  protoimpl.MessageState `protogen:"open.v1"`
	CompanyId              string                 `protobuf:"bytes,1,opt,name=company_id,json=companyId,proto3" json:"company_id,omitempty"`
	MemberId               string                 `protobuf:"bytes,2,opt,name=member_id,json=memberId,proto3" json:"member_id,omitempty"`
	ExpectedCompanyVersion int64                  `protobuf:"varint,3,opt,name=expected_company_version,json=expectedCompanyVersion,proto3" json:"expected_company_version,omitempty"`
	ExpectedVersion        int64                  `protobuf:"varint,4,opt,name=expected_version,json=expectedVersion,proto3" json:"expected_version,omitempty"`
	Reason                 string                 `protobuf:"bytes,5,opt,name=reason,proto3" json:"reason,omitempty"`
	unknownFields          protoimpl.UnknownFields
	sizeCache              protoimpl.SizeCache
}

func (x *RemoveMemberRequest) Reset() {
	*x = RemoveMemberRequest{}
	mi := &file_careeria_company_v1_membership_service_proto_msgTypes[16]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *RemoveMemberRequest) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*RemoveMemberRequest) ProtoMessage() {}

func (x *RemoveMemberRequest) ProtoReflect() protoreflect.Message {
	mi := &file_careeria_company_v1_membership_service_proto_msgTypes[16]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*RemoveMemberRequest) Descriptor() ([]byte, []int) {
	return file_careeria_company_v1_membership_service_proto_rawDescGZIP(), []int{16}
}

func (x *RemoveMemberRequest) GetCompanyId() string {
	if x != nil {
		return x.CompanyId
	}
	return ""
}

func (x *RemoveMemberRequest) GetMemberId() string {
	if x != nil {
		return x.MemberId
	}
	return ""
}

func (x *RemoveMemberRequest) GetExpectedCompanyVersion() int64 {
	if x != nil {
		return x.ExpectedCompanyVersion
	}
	return 0
}

func (x *RemoveMemberRequest) GetExpectedVersion() int64 {
	if x != nil {
		return x.ExpectedVersion
	}
	return 0
}

func (x *RemoveMemberRequest) GetReason() string {
	if x != nil {
		return x.Reason
	}
	return ""
}

type RemoveMemberResponse struct {
	state          protoimpl.MessageState `protogen:"open.v1"`
	Member         *Member                `protobuf:"bytes,1,opt,name=member,proto3" json:"member,omitempty"`
	CompanyVersion int64                  `protobuf:"varint,2,opt,name=company_version,json=companyVersion,proto3" json:"company_version,omitempty"`
	unknownFields  protoimpl.UnknownFields
	sizeCache      protoimpl.SizeCache
}

func (x *RemoveMemberResponse) Reset() {
	*x = RemoveMemberResponse{}
	mi := &file_careeria_company_v1_membership_service_proto_msgTypes[17]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *RemoveMemberResponse) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*RemoveMemberResponse) ProtoMessage() {}

func (x *RemoveMemberResponse) ProtoReflect() protoreflect.Message {
	mi := &file_careeria_company_v1_membership_service_proto_msgTypes[17]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*RemoveMemberResponse) Descriptor() ([]byte, []int) {
	return file_careeria_company_v1_membership_service_proto_rawDescGZIP(), []int{17}
}

func (x *RemoveMemberResponse) GetMember() *Member {
	if x != nil {
		return x.Member
	}
	return nil
}

func (x *RemoveMemberResponse) GetCompanyVersion() int64 {
	if x != nil {
		return x.CompanyVersion
	}
	return 0
}

type LeaveCompanyRequest struct {
	state                  protoimpl.MessageState `protogen:"open.v1"`
	CompanyId              string                 `protobuf:"bytes,1,opt,name=company_id,json=companyId,proto3" json:"company_id,omitempty"`
	ExpectedCompanyVersion int64                  `protobuf:"varint,2,opt,name=expected_company_version,json=expectedCompanyVersion,proto3" json:"expected_company_version,omitempty"`
	ExpectedMemberVersion  int64                  `protobuf:"varint,3,opt,name=expected_member_version,json=expectedMemberVersion,proto3" json:"expected_member_version,omitempty"`
	Reason                 string                 `protobuf:"bytes,4,opt,name=reason,proto3" json:"reason,omitempty"`
	unknownFields          protoimpl.UnknownFields
	sizeCache              protoimpl.SizeCache
}

func (x *LeaveCompanyRequest) Reset() {
	*x = LeaveCompanyRequest{}
	mi := &file_careeria_company_v1_membership_service_proto_msgTypes[18]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *LeaveCompanyRequest) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*LeaveCompanyRequest) ProtoMessage() {}

func (x *LeaveCompanyRequest) ProtoReflect() protoreflect.Message {
	mi := &file_careeria_company_v1_membership_service_proto_msgTypes[18]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*LeaveCompanyRequest) Descriptor() ([]byte, []int) {
	return file_careeria_company_v1_membership_service_proto_rawDescGZIP(), []int{18}
}

func (x *LeaveCompanyRequest) GetCompanyId() string {
	if x != nil {
		return x.CompanyId
	}
	return ""
}

func (x *LeaveCompanyRequest) GetExpectedCompanyVersion() int64 {
	if x != nil {
		return x.ExpectedCompanyVersion
	}
	return 0
}

func (x *LeaveCompanyRequest) GetExpectedMemberVersion() int64 {
	if x != nil {
		return x.ExpectedMemberVersion
	}
	return 0
}

func (x *LeaveCompanyRequest) GetReason() string {
	if x != nil {
		return x.Reason
	}
	return ""
}

type LeaveCompanyResponse struct {
	state          protoimpl.MessageState `protogen:"open.v1"`
	Member         *Member                `protobuf:"bytes,1,opt,name=member,proto3" json:"member,omitempty"`
	CompanyVersion int64                  `protobuf:"varint,2,opt,name=company_version,json=companyVersion,proto3" json:"company_version,omitempty"`
	unknownFields  protoimpl.UnknownFields
	sizeCache      protoimpl.SizeCache
}

func (x *LeaveCompanyResponse) Reset() {
	*x = LeaveCompanyResponse{}
	mi := &file_careeria_company_v1_membership_service_proto_msgTypes[19]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *LeaveCompanyResponse) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*LeaveCompanyResponse) ProtoMessage() {}

func (x *LeaveCompanyResponse) ProtoReflect() protoreflect.Message {
	mi := &file_careeria_company_v1_membership_service_proto_msgTypes[19]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*LeaveCompanyResponse) Descriptor() ([]byte, []int) {
	return file_careeria_company_v1_membership_service_proto_rawDescGZIP(), []int{19}
}

func (x *LeaveCompanyResponse) GetMember() *Member {
	if x != nil {
		return x.Member
	}
	return nil
}

func (x *LeaveCompanyResponse) GetCompanyVersion() int64 {
	if x != nil {
		return x.CompanyVersion
	}
	return 0
}

type ListMembersRequest struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	CompanyId     string                 `protobuf:"bytes,1,opt,name=company_id,json=companyId,proto3" json:"company_id,omitempty"`
	Statuses      []MemberStatus         `protobuf:"varint,2,rep,packed,name=statuses,proto3,enum=careeria.company.v1.MemberStatus" json:"statuses,omitempty"`
	PageSize      int32                  `protobuf:"varint,3,opt,name=page_size,json=pageSize,proto3" json:"page_size,omitempty"`
	PageToken     string                 `protobuf:"bytes,4,opt,name=page_token,json=pageToken,proto3" json:"page_token,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *ListMembersRequest) Reset() {
	*x = ListMembersRequest{}
	mi := &file_careeria_company_v1_membership_service_proto_msgTypes[20]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *ListMembersRequest) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*ListMembersRequest) ProtoMessage() {}

func (x *ListMembersRequest) ProtoReflect() protoreflect.Message {
	mi := &file_careeria_company_v1_membership_service_proto_msgTypes[20]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*ListMembersRequest) Descriptor() ([]byte, []int) {
	return file_careeria_company_v1_membership_service_proto_rawDescGZIP(), []int{20}
}

func (x *ListMembersRequest) GetCompanyId() string {
	if x != nil {
		return x.CompanyId
	}
	return ""
}

func (x *ListMembersRequest) GetStatuses() []MemberStatus {
	if x != nil {
		return x.Statuses
	}
	return nil
}

func (x *ListMembersRequest) GetPageSize() int32 {
	if x != nil {
		return x.PageSize
	}
	return 0
}

func (x *ListMembersRequest) GetPageToken() string {
	if x != nil {
		return x.PageToken
	}
	return ""
}

type ListMembersResponse struct {
	state          protoimpl.MessageState `protogen:"open.v1"`
	Members        []*Member              `protobuf:"bytes,1,rep,name=members,proto3" json:"members,omitempty"`
	NextPageToken  string                 `protobuf:"bytes,2,opt,name=next_page_token,json=nextPageToken,proto3" json:"next_page_token,omitempty"`
	CompanyVersion int64                  `protobuf:"varint,3,opt,name=company_version,json=companyVersion,proto3" json:"company_version,omitempty"`
	unknownFields  protoimpl.UnknownFields
	sizeCache      protoimpl.SizeCache
}

func (x *ListMembersResponse) Reset() {
	*x = ListMembersResponse{}
	mi := &file_careeria_company_v1_membership_service_proto_msgTypes[21]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *ListMembersResponse) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*ListMembersResponse) ProtoMessage() {}

func (x *ListMembersResponse) ProtoReflect() protoreflect.Message {
	mi := &file_careeria_company_v1_membership_service_proto_msgTypes[21]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*ListMembersResponse) Descriptor() ([]byte, []int) {
	return file_careeria_company_v1_membership_service_proto_rawDescGZIP(), []int{21}
}

func (x *ListMembersResponse) GetMembers() []*Member {
	if x != nil {
		return x.Members
	}
	return nil
}

func (x *ListMembersResponse) GetNextPageToken() string {
	if x != nil {
		return x.NextPageToken
	}
	return ""
}

func (x *ListMembersResponse) GetCompanyVersion() int64 {
	if x != nil {
		return x.CompanyVersion
	}
	return 0
}

type ListInvitationsRequest struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	CompanyId     string                 `protobuf:"bytes,1,opt,name=company_id,json=companyId,proto3" json:"company_id,omitempty"`
	Statuses      []InvitationStatus     `protobuf:"varint,2,rep,packed,name=statuses,proto3,enum=careeria.company.v1.InvitationStatus" json:"statuses,omitempty"`
	PageSize      int32                  `protobuf:"varint,3,opt,name=page_size,json=pageSize,proto3" json:"page_size,omitempty"`
	PageToken     string                 `protobuf:"bytes,4,opt,name=page_token,json=pageToken,proto3" json:"page_token,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *ListInvitationsRequest) Reset() {
	*x = ListInvitationsRequest{}
	mi := &file_careeria_company_v1_membership_service_proto_msgTypes[22]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *ListInvitationsRequest) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*ListInvitationsRequest) ProtoMessage() {}

func (x *ListInvitationsRequest) ProtoReflect() protoreflect.Message {
	mi := &file_careeria_company_v1_membership_service_proto_msgTypes[22]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*ListInvitationsRequest) Descriptor() ([]byte, []int) {
	return file_careeria_company_v1_membership_service_proto_rawDescGZIP(), []int{22}
}

func (x *ListInvitationsRequest) GetCompanyId() string {
	if x != nil {
		return x.CompanyId
	}
	return ""
}

func (x *ListInvitationsRequest) GetStatuses() []InvitationStatus {
	if x != nil {
		return x.Statuses
	}
	return nil
}

func (x *ListInvitationsRequest) GetPageSize() int32 {
	if x != nil {
		return x.PageSize
	}
	return 0
}

func (x *ListInvitationsRequest) GetPageToken() string {
	if x != nil {
		return x.PageToken
	}
	return ""
}

type ListInvitationsResponse struct {
	state          protoimpl.MessageState `protogen:"open.v1"`
	Invitations    []*Invitation          `protobuf:"bytes,1,rep,name=invitations,proto3" json:"invitations,omitempty"`
	NextPageToken  string                 `protobuf:"bytes,2,opt,name=next_page_token,json=nextPageToken,proto3" json:"next_page_token,omitempty"`
	CompanyVersion int64                  `protobuf:"varint,3,opt,name=company_version,json=companyVersion,proto3" json:"company_version,omitempty"`
	unknownFields  protoimpl.UnknownFields
	sizeCache      protoimpl.SizeCache
}

func (x *ListInvitationsResponse) Reset() {
	*x = ListInvitationsResponse{}
	mi := &file_careeria_company_v1_membership_service_proto_msgTypes[23]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *ListInvitationsResponse) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*ListInvitationsResponse) ProtoMessage() {}

func (x *ListInvitationsResponse) ProtoReflect() protoreflect.Message {
	mi := &file_careeria_company_v1_membership_service_proto_msgTypes[23]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*ListInvitationsResponse) Descriptor() ([]byte, []int) {
	return file_careeria_company_v1_membership_service_proto_rawDescGZIP(), []int{23}
}

func (x *ListInvitationsResponse) GetInvitations() []*Invitation {
	if x != nil {
		return x.Invitations
	}
	return nil
}

func (x *ListInvitationsResponse) GetNextPageToken() string {
	if x != nil {
		return x.NextPageToken
	}
	return ""
}

func (x *ListInvitationsResponse) GetCompanyVersion() int64 {
	if x != nil {
		return x.CompanyVersion
	}
	return 0
}

var File_careeria_company_v1_membership_service_proto protoreflect.FileDescriptor

const file_careeria_company_v1_membership_service_proto_rawDesc = "" +
	"\n" +
	",careeria/company/v1/membership_service.proto\x12\x13careeria.company.v1\x1a%authentication/policy/v1/policy.proto\x1a!careeria/company/v1/company.proto\x1a\x1cgoogle/api/annotations.proto\x1a\x1fgoogle/api/field_behavior.proto\x1a\x1fgoogle/protobuf/timestamp.proto\x1a.protoc-gen-openapiv2/options/annotations.proto\x1a\x17validate/validate.proto\"\x9c\x03\n" +
	"\x13InviteMemberRequest\x12*\n" +
	"\n" +
	"company_id\x18\x01 \x01(\tB\v\xe0A\x02\xfaB\x05r\x03\xb0\x01\x01R\tcompanyId\x12D\n" +
	"\x18expected_company_version\x18\x02 \x01(\x03B\n" +
	"\xe0A\x02\xfaB\x04\"\x02 \x00R\x16expectedCompanyVersion\x127\n" +
	"\x11create_request_id\x18\x03 \x01(\tB\v\xe0A\x02\xfaB\x05r\x03\xb0\x01\x01R\x0fcreateRequestId\x12;\n" +
	"\x13invitee_identity_id\x18\x04 \x01(\tB\v\xe0A\x02\xfaB\x05r\x03\xb0\x01\x01R\x11inviteeIdentityId\x12U\n" +
	"\rproposed_role\x18\x05 \x01(\x0e2\x1f.careeria.company.v1.MemberRoleB\x0f\xe0A\x02\xfaB\t\x82\x01\x06\x10\x01 \x00 \x01R\fproposedRole\x12F\n" +
	"\n" +
	"expires_at\x18\x06 \x01(\v2\x1a.google.protobuf.TimestampB\v\xe0A\x02\xfaB\x05\xb2\x01\x02\b\x01R\texpiresAt\"\x80\x01\n" +
	"\x14InviteMemberResponse\x12?\n" +
	"\n" +
	"invitation\x18\x01 \x01(\v2\x1f.careeria.company.v1.InvitationR\n" +
	"invitation\x12'\n" +
	"\x0fcompany_version\x18\x02 \x01(\x03R\x0ecompanyVersion\"t\n" +
	"\x14GetInvitationRequest\x12*\n" +
	"\n" +
	"company_id\x18\x01 \x01(\tB\v\xe0A\x02\xfaB\x05r\x03\xb0\x01\x01R\tcompanyId\x120\n" +
	"\rinvitation_id\x18\x02 \x01(\tB\v\xe0A\x02\xfaB\x05r\x03\xb0\x01\x01R\finvitationId\"\x81\x01\n" +
	"\x15GetInvitationResponse\x12?\n" +
	"\n" +
	"invitation\x18\x01 \x01(\v2\x1f.careeria.company.v1.InvitationR\n" +
	"invitation\x12'\n" +
	"\x0fcompany_version\x18\x02 \x01(\x03R\x0ecompanyVersion\"\xf4\x01\n" +
	"\x17RevokeInvitationRequest\x12*\n" +
	"\n" +
	"company_id\x18\x01 \x01(\tB\v\xe0A\x02\xfaB\x05r\x03\xb0\x01\x01R\tcompanyId\x120\n" +
	"\rinvitation_id\x18\x02 \x01(\tB\v\xe0A\x02\xfaB\x05r\x03\xb0\x01\x01R\finvitationId\x12D\n" +
	"\x18expected_company_version\x18\x03 \x01(\x03B\n" +
	"\xe0A\x02\xfaB\x04\"\x02 \x00R\x16expectedCompanyVersion\x125\n" +
	"\x10expected_version\x18\x04 \x01(\x03B\n" +
	"\xe0A\x02\xfaB\x04\"\x02 \x00R\x0fexpectedVersion\"\x84\x01\n" +
	"\x18RevokeInvitationResponse\x12?\n" +
	"\n" +
	"invitation\x18\x01 \x01(\v2\x1f.careeria.company.v1.InvitationR\n" +
	"invitation\x12'\n" +
	"\x0fcompany_version\x18\x02 \x01(\x03R\x0ecompanyVersion\"\xf4\x01\n" +
	"\x17AcceptInvitationRequest\x12*\n" +
	"\n" +
	"company_id\x18\x01 \x01(\tB\v\xe0A\x02\xfaB\x05r\x03\xb0\x01\x01R\tcompanyId\x120\n" +
	"\rinvitation_id\x18\x02 \x01(\tB\v\xe0A\x02\xfaB\x05r\x03\xb0\x01\x01R\finvitationId\x12D\n" +
	"\x18expected_company_version\x18\x03 \x01(\x03B\n" +
	"\xe0A\x02\xfaB\x04\"\x02 \x00R\x16expectedCompanyVersion\x125\n" +
	"\x10expected_version\x18\x04 \x01(\x03B\n" +
	"\xe0A\x02\xfaB\x04\"\x02 \x00R\x0fexpectedVersion\"\xb9\x01\n" +
	"\x18AcceptInvitationResponse\x12?\n" +
	"\n" +
	"invitation\x18\x01 \x01(\v2\x1f.careeria.company.v1.InvitationR\n" +
	"invitation\x123\n" +
	"\x06member\x18\x02 \x01(\v2\x1b.careeria.company.v1.MemberR\x06member\x12'\n" +
	"\x0fcompany_version\x18\x03 \x01(\x03R\x0ecompanyVersion\"\xac\x02\n" +
	"\x11ChangeRoleRequest\x12*\n" +
	"\n" +
	"company_id\x18\x01 \x01(\tB\v\xe0A\x02\xfaB\x05r\x03\xb0\x01\x01R\tcompanyId\x12(\n" +
	"\tmember_id\x18\x02 \x01(\tB\v\xe0A\x02\xfaB\x05r\x03\xb0\x01\x01R\bmemberId\x12D\n" +
	"\x18expected_company_version\x18\x03 \x01(\x03B\n" +
	"\xe0A\x02\xfaB\x04\"\x02 \x00R\x16expectedCompanyVersion\x125\n" +
	"\x10expected_version\x18\x04 \x01(\x03B\n" +
	"\xe0A\x02\xfaB\x04\"\x02 \x00R\x0fexpectedVersion\x12D\n" +
	"\x04role\x18\x05 \x01(\x0e2\x1f.careeria.company.v1.MemberRoleB\x0f\xe0A\x02\xfaB\t\x82\x01\x06\x10\x01 \x00 \x01R\x04role\"r\n" +
	"\x12ChangeRoleResponse\x123\n" +
	"\x06member\x18\x01 \x01(\v2\x1b.careeria.company.v1.MemberR\x06member\x12'\n" +
	"\x0fcompany_version\x18\x02 \x01(\x03R\x0ecompanyVersion\"\xea\x01\n" +
	"\x15GrantOwnershipRequest\x12*\n" +
	"\n" +
	"company_id\x18\x01 \x01(\tB\v\xe0A\x02\xfaB\x05r\x03\xb0\x01\x01R\tcompanyId\x12(\n" +
	"\tmember_id\x18\x02 \x01(\tB\v\xe0A\x02\xfaB\x05r\x03\xb0\x01\x01R\bmemberId\x12D\n" +
	"\x18expected_company_version\x18\x03 \x01(\x03B\n" +
	"\xe0A\x02\xfaB\x04\"\x02 \x00R\x16expectedCompanyVersion\x125\n" +
	"\x10expected_version\x18\x04 \x01(\x03B\n" +
	"\xe0A\x02\xfaB\x04\"\x02 \x00R\x0fexpectedVersion\"v\n" +
	"\x16GrantOwnershipResponse\x123\n" +
	"\x06member\x18\x01 \x01(\v2\x1b.careeria.company.v1.MemberR\x06member\x12'\n" +
	"\x0fcompany_version\x18\x02 \x01(\x03R\x0ecompanyVersion\"\x81\x02\n" +
	"\x14SuspendMemberRequest\x12*\n" +
	"\n" +
	"company_id\x18\x01 \x01(\tB\v\xe0A\x02\xfaB\x05r\x03\xb0\x01\x01R\tcompanyId\x12(\n" +
	"\tmember_id\x18\x02 \x01(\tB\v\xe0A\x02\xfaB\x05r\x03\xb0\x01\x01R\bmemberId\x12D\n" +
	"\x18expected_company_version\x18\x03 \x01(\x03B\n" +
	"\xe0A\x02\xfaB\x04\"\x02 \x00R\x16expectedCompanyVersion\x125\n" +
	"\x10expected_version\x18\x04 \x01(\x03B\n" +
	"\xe0A\x02\xfaB\x04\"\x02 \x00R\x0fexpectedVersion\x12\x16\n" +
	"\x06reason\x18\x05 \x01(\tR\x06reason\"u\n" +
	"\x15SuspendMemberResponse\x123\n" +
	"\x06member\x18\x01 \x01(\v2\x1b.careeria.company.v1.MemberR\x06member\x12'\n" +
	"\x0fcompany_version\x18\x02 \x01(\x03R\x0ecompanyVersion\"\xe9\x01\n" +
	"\x14RestoreMemberRequest\x12*\n" +
	"\n" +
	"company_id\x18\x01 \x01(\tB\v\xe0A\x02\xfaB\x05r\x03\xb0\x01\x01R\tcompanyId\x12(\n" +
	"\tmember_id\x18\x02 \x01(\tB\v\xe0A\x02\xfaB\x05r\x03\xb0\x01\x01R\bmemberId\x12D\n" +
	"\x18expected_company_version\x18\x03 \x01(\x03B\n" +
	"\xe0A\x02\xfaB\x04\"\x02 \x00R\x16expectedCompanyVersion\x125\n" +
	"\x10expected_version\x18\x04 \x01(\x03B\n" +
	"\xe0A\x02\xfaB\x04\"\x02 \x00R\x0fexpectedVersion\"u\n" +
	"\x15RestoreMemberResponse\x123\n" +
	"\x06member\x18\x01 \x01(\v2\x1b.careeria.company.v1.MemberR\x06member\x12'\n" +
	"\x0fcompany_version\x18\x02 \x01(\x03R\x0ecompanyVersion\"\x80\x02\n" +
	"\x13RemoveMemberRequest\x12*\n" +
	"\n" +
	"company_id\x18\x01 \x01(\tB\v\xe0A\x02\xfaB\x05r\x03\xb0\x01\x01R\tcompanyId\x12(\n" +
	"\tmember_id\x18\x02 \x01(\tB\v\xe0A\x02\xfaB\x05r\x03\xb0\x01\x01R\bmemberId\x12D\n" +
	"\x18expected_company_version\x18\x03 \x01(\x03B\n" +
	"\xe0A\x02\xfaB\x04\"\x02 \x00R\x16expectedCompanyVersion\x125\n" +
	"\x10expected_version\x18\x04 \x01(\x03B\n" +
	"\xe0A\x02\xfaB\x04\"\x02 \x00R\x0fexpectedVersion\x12\x16\n" +
	"\x06reason\x18\x05 \x01(\tR\x06reason\"t\n" +
	"\x14RemoveMemberResponse\x123\n" +
	"\x06member\x18\x01 \x01(\v2\x1b.careeria.company.v1.MemberR\x06member\x12'\n" +
	"\x0fcompany_version\x18\x02 \x01(\x03R\x0ecompanyVersion\"\xe3\x01\n" +
	"\x13LeaveCompanyRequest\x12*\n" +
	"\n" +
	"company_id\x18\x01 \x01(\tB\v\xe0A\x02\xfaB\x05r\x03\xb0\x01\x01R\tcompanyId\x12D\n" +
	"\x18expected_company_version\x18\x02 \x01(\x03B\n" +
	"\xe0A\x02\xfaB\x04\"\x02 \x00R\x16expectedCompanyVersion\x12B\n" +
	"\x17expected_member_version\x18\x03 \x01(\x03B\n" +
	"\xe0A\x02\xfaB\x04\"\x02 \x00R\x15expectedMemberVersion\x12\x16\n" +
	"\x06reason\x18\x04 \x01(\tR\x06reason\"t\n" +
	"\x14LeaveCompanyResponse\x123\n" +
	"\x06member\x18\x01 \x01(\v2\x1b.careeria.company.v1.MemberR\x06member\x12'\n" +
	"\x0fcompany_version\x18\x02 \x01(\x03R\x0ecompanyVersion\"\xe1\x01\n" +
	"\x12ListMembersRequest\x12*\n" +
	"\n" +
	"company_id\x18\x01 \x01(\tB\v\xe0A\x02\xfaB\x05r\x03\xb0\x01\x01R\tcompanyId\x12U\n" +
	"\bstatuses\x18\x02 \x03(\x0e2!.careeria.company.v1.MemberStatusB\x16\xe0A\x02\xfaB\x10\x92\x01\r\b\x01\x18\x01\"\a\x82\x01\x04\x10\x01 \x00R\bstatuses\x12)\n" +
	"\tpage_size\x18\x03 \x01(\x05B\f\xe0A\x02\xfaB\x06\x1a\x04\x18d(\x01R\bpageSize\x12\x1d\n" +
	"\n" +
	"page_token\x18\x04 \x01(\tR\tpageToken\"\x9d\x01\n" +
	"\x13ListMembersResponse\x125\n" +
	"\amembers\x18\x01 \x03(\v2\x1b.careeria.company.v1.MemberR\amembers\x12&\n" +
	"\x0fnext_page_token\x18\x02 \x01(\tR\rnextPageToken\x12'\n" +
	"\x0fcompany_version\x18\x03 \x01(\x03R\x0ecompanyVersion\"\xe9\x01\n" +
	"\x16ListInvitationsRequest\x12*\n" +
	"\n" +
	"company_id\x18\x01 \x01(\tB\v\xe0A\x02\xfaB\x05r\x03\xb0\x01\x01R\tcompanyId\x12Y\n" +
	"\bstatuses\x18\x02 \x03(\x0e2%.careeria.company.v1.InvitationStatusB\x16\xe0A\x02\xfaB\x10\x92\x01\r\b\x01\x18\x01\"\a\x82\x01\x04\x10\x01 \x00R\bstatuses\x12)\n" +
	"\tpage_size\x18\x03 \x01(\x05B\f\xe0A\x02\xfaB\x06\x1a\x04\x18d(\x01R\bpageSize\x12\x1d\n" +
	"\n" +
	"page_token\x18\x04 \x01(\tR\tpageToken\"\xad\x01\n" +
	"\x17ListInvitationsResponse\x12A\n" +
	"\vinvitations\x18\x01 \x03(\v2\x1f.careeria.company.v1.InvitationR\vinvitations\x12&\n" +
	"\x0fnext_page_token\x18\x02 \x01(\tR\rnextPageToken\x12'\n" +
	"\x0fcompany_version\x18\x03 \x01(\x03R\x0ecompanyVersion2\xb2,\n" +
	"\x11MembershipService\x12\xf5\x03\n" +
	"\fInviteMember\x12(.careeria.company.v1.InviteMemberRequest\x1a).careeria.company.v1.InviteMemberResponse\"\x8f\x03\x92A\xd2\x02\n" +
	"\x12Company Membership\x12'Пригласить участника\x1a\xfd\x01Создаёт приглашение существующей identity на указанную роль и срок; OWNER назначается отдельной командой, уведомление доставляется асинхронно.*\x13CompanyInviteMember\x88\xb5\x18\x01\x82\xd3\xe4\x93\x02/:\x01*\"*/api/v1/companies/{company_id}/invitations\x12\x84\x04\n" +
	"\rGetInvitation\x12).careeria.company.v1.GetInvitationRequest\x1a*.careeria.company.v1.GetInvitationResponse\"\x9b\x03\x92A\xd1\x02\n" +
	"\x12Company Membership\x12'Получить приглашение\x1a\xfb\x01Возвращает конкретное приглашение его получателю или уполномоченному представителю и текущую версию компании для последующей команды.*\x14CompanyGetInvitation\x88\xb5\x18\x01\x82\xd3\xe4\x93\x02<\x12:/api/v1/companies/{company_id}/invitations/{invitation_id}\x12\xc7\x03\n" +
	"\x10RevokeInvitation\x12,.careeria.company.v1.RevokeInvitationRequest\x1a-.careeria.company.v1.RevokeInvitationResponse\"\xd5\x02\x92A\x81\x02\n" +
	"\x12Company Membership\x12'Отозвать приглашение\x1a\xa8\x01Отзывает PENDING-приглашение с проверкой версии; уже принятое приглашение не удаляет членство.*\x17CompanyRevokeInvitation\x88\xb5\x18\x01\x82\xd3\xe4\x93\x02F:\x01*\"A/api/v1/companies/{company_id}/invitations/{invitation_id}/revoke\x12\xc2\x04\n" +
	"\x10AcceptInvitation\x12,.careeria.company.v1.AcceptInvitationRequest\x1a-.careeria.company.v1.AcceptInvitationResponse\"\xd0\x03\x92A\xfc\x02\n" +
	"\x12Company Membership\x12%Принять приглашение\x1a\xa5\x02Получатель принимает действующее приглашение и создаёт членство или реактивирует REMOVED; повтор принятия не восстанавливает впоследствии удалённого участника.*\x17CompanyAcceptInvitation\x88\xb5\x18\x01\x82\xd3\xe4\x93\x02F:\x01*\"A/api/v1/companies/{company_id}/invitations/{invitation_id}/accept\x12\xb5\x03\n" +
	"\n" +
	"ChangeRole\x12&.careeria.company.v1.ChangeRoleRequest\x1a'.careeria.company.v1.ChangeRoleResponse\"\xd5\x02\x92A\x8b\x02\n" +
	"\x12Company Membership\x12,Изменить роль участника\x1a\xb3\x01Меняет роль ACTIVE-участника; понижение последнего ACTIVE OWNER запрещено, назначение OWNER требует GrantOwnership.*\x11CompanyChangeRole\x88\xb5\x18\x01\x82\xd3\xe4\x93\x02<:\x01*\x1a7/api/v1/companies/{company_id}/members/{member_id}/role\x12\xd5\x03\n" +
	"\x0eGrantOwnership\x12*.careeria.company.v1.GrantOwnershipRequest\x1a+.careeria.company.v1.GrantOwnershipResponse\"\xe9\x02\x92A\x9a\x02\n" +
	"\x12Company Membership\x12%Назначить владельца\x1a\xc5\x01По отдельному полномочию назначает OWNER уже активному участнику; операция не выполняется через приглашение.*\x15CompanyGrantOwnership\x88\xb5\x18\x01\x82\xd3\xe4\x93\x02A:\x01*\"</api/v1/companies/{company_id}/members/{member_id}/ownership\x12\xae\x03\n" +
	"\rSuspendMember\x12).careeria.company.v1.SuspendMemberRequest\x1a*.careeria.company.v1.SuspendMemberResponse\"\xc5\x02\x92A\xf8\x01\n" +
	"\x12Company Membership\x12+Приостановить членство\x1a\x9e\x01Переводит ACTIVE-членство в SUSPENDED, сохраняя роль; последнего ACTIVE OWNER приостановить нельзя.*\x14CompanySuspendMember\x88\xb5\x18\x01\x82\xd3\xe4\x93\x02?:\x01*\":/api/v1/companies/{company_id}/members/{member_id}/suspend\x12\xd2\x03\n" +
	"\rRestoreMember\x12).careeria.company.v1.RestoreMemberRequest\x1a*.careeria.company.v1.RestoreMemberResponse\"\xe9\x02\x92A\x9c\x02\n" +
	"\x12Company Membership\x12JВосстановить приостановленное членство\x1a\xa3\x01Возвращает SUSPENDED в ACTIVE с прежней ролью; REMOVED восстанавливается только новым приглашением.*\x14CompanyRestoreMember\x88\xb5\x18\x01\x82\xd3\xe4\x93\x02?:\x01*\":/api/v1/companies/{company_id}/members/{member_id}/restore\x12\xa3\x03\n" +
	"\fRemoveMember\x12(.careeria.company.v1.RemoveMemberRequest\x1a).careeria.company.v1.RemoveMemberResponse\"\xbd\x02\x92A\xf1\x01\n" +
	"\x12Company Membership\x12%Исключить участника\x1a\x9e\x01Переводит членство в REMOVED и сохраняет историю; последний ACTIVE OWNER защищён от исключения.*\x13CompanyRemoveMember\x88\xb5\x18\x01\x82\xd3\xe4\x93\x02>:\x01*\"9/api/v1/companies/{company_id}/members/{member_id}/remove\x12\xb5\x03\n" +
	"\fLeaveCompany\x12(.careeria.company.v1.LeaveCompanyRequest\x1a).careeria.company.v1.LeaveCompanyResponse\"\xcf\x02\x92A\x8d\x02\n" +
	"\x12Company Membership\x12!Покинуть компанию\x1a\xbe\x01Инициатор из доверенного контекста прекращает собственное членство; выход последнего ACTIVE OWNER запрещён.*\x13CompanyLeaveCompany\x88\xb5\x18\x01\x82\xd3\xe4\x93\x024:\x01*\"//api/v1/companies/{company_id}/members/me/leave\x12\xc2\x03\n" +
	"\vListMembers\x12'.careeria.company.v1.ListMembersRequest\x1a(.careeria.company.v1.ListMembersResponse\"\xdf\x02\x92A\xa9\x02\n" +
	"\x12Company Membership\x126Получить участников компании\x1a\xc6\x01Возвращает страницу участников с указанными состояниями в порядке created_at и id; контакты Identity не раскрываются.*\x12CompanyListMembers\x88\xb5\x18\x01\x82\xd3\xe4\x93\x02(\x12&/api/v1/companies/{company_id}/members\x12\xd5\x03\n" +
	"\x0fListInvitations\x12+.careeria.company.v1.ListInvitationsRequest\x1a,.careeria.company.v1.ListInvitationsResponse\"\xe6\x02\x92A\xac\x02\n" +
	"\x12Company Membership\x128Получить приглашения компании\x1a\xc3\x01Уполномоченный представитель получает страницу приглашений с указанными состояниями в порядке created_at и id.*\x16CompanyListInvitations\x88\xb5\x18\x01\x82\xd3\xe4\x93\x02,\x12*/api/v1/companies/{company_id}/invitationsBJZHgithub.com/krackl1n/careeria/contracts/gen/careeria/company/v1;companyv1b\x06proto3"

var (
	file_careeria_company_v1_membership_service_proto_rawDescOnce sync.Once
	file_careeria_company_v1_membership_service_proto_rawDescData []byte
)

func file_careeria_company_v1_membership_service_proto_rawDescGZIP() []byte {
	file_careeria_company_v1_membership_service_proto_rawDescOnce.Do(func() {
		file_careeria_company_v1_membership_service_proto_rawDescData = protoimpl.X.CompressGZIP(unsafe.Slice(unsafe.StringData(file_careeria_company_v1_membership_service_proto_rawDesc), len(file_careeria_company_v1_membership_service_proto_rawDesc)))
	})
	return file_careeria_company_v1_membership_service_proto_rawDescData
}

var file_careeria_company_v1_membership_service_proto_msgTypes = make([]protoimpl.MessageInfo, 24)
var file_careeria_company_v1_membership_service_proto_goTypes = []any{
	(*InviteMemberRequest)(nil),
	(*InviteMemberResponse)(nil),
	(*GetInvitationRequest)(nil),
	(*GetInvitationResponse)(nil),
	(*RevokeInvitationRequest)(nil),
	(*RevokeInvitationResponse)(nil),
	(*AcceptInvitationRequest)(nil),
	(*AcceptInvitationResponse)(nil),
	(*ChangeRoleRequest)(nil),
	(*ChangeRoleResponse)(nil),
	(*GrantOwnershipRequest)(nil),
	(*GrantOwnershipResponse)(nil),
	(*SuspendMemberRequest)(nil),
	(*SuspendMemberResponse)(nil),
	(*RestoreMemberRequest)(nil),
	(*RestoreMemberResponse)(nil),
	(*RemoveMemberRequest)(nil),
	(*RemoveMemberResponse)(nil),
	(*LeaveCompanyRequest)(nil),
	(*LeaveCompanyResponse)(nil),
	(*ListMembersRequest)(nil),
	(*ListMembersResponse)(nil),
	(*ListInvitationsRequest)(nil),
	(*ListInvitationsResponse)(nil),
	(MemberRole)(0),
	(*timestamppb.Timestamp)(nil),
	(*Invitation)(nil),
	(*Member)(nil),
	(MemberStatus)(0),
	(InvitationStatus)(0),
}
var file_careeria_company_v1_membership_service_proto_depIdxs = []int32{
	24,
	25,
	26,
	26,
	26,
	26,
	27,
	24,
	27,
	27,
	27,
	27,
	27,
	27,
	28,
	27,
	29,
	26,
	0,
	2,
	4,
	6,
	8,
	10,
	12,
	14,
	16,
	18,
	20,
	22,
	1,
	3,
	5,
	7,
	9,
	11,
	13,
	15,
	17,
	19,
	21,
	23,
	30,
	18,
	18,
	18,
	0,
}

func init() { file_careeria_company_v1_membership_service_proto_init() }
func file_careeria_company_v1_membership_service_proto_init() {
	if File_careeria_company_v1_membership_service_proto != nil {
		return
	}
	file_careeria_company_v1_company_proto_init()
	type x struct{}
	out := protoimpl.TypeBuilder{
		File: protoimpl.DescBuilder{
			GoPackagePath: reflect.TypeOf(x{}).PkgPath(),
			RawDescriptor: unsafe.Slice(unsafe.StringData(file_careeria_company_v1_membership_service_proto_rawDesc), len(file_careeria_company_v1_membership_service_proto_rawDesc)),
			NumEnums:      0,
			NumMessages:   24,
			NumExtensions: 0,
			NumServices:   1,
		},
		GoTypes:           file_careeria_company_v1_membership_service_proto_goTypes,
		DependencyIndexes: file_careeria_company_v1_membership_service_proto_depIdxs,
		MessageInfos:      file_careeria_company_v1_membership_service_proto_msgTypes,
	}.Build()
	File_careeria_company_v1_membership_service_proto = out.File
	file_careeria_company_v1_membership_service_proto_goTypes = nil
	file_careeria_company_v1_membership_service_proto_depIdxs = nil
}
