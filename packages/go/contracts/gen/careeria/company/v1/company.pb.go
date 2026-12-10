// Code generated. DO NOT EDIT.

package companyv1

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

type CompanyLifecycle int32

const (
	CompanyLifecycle_COMPANY_LIFECYCLE_UNSPECIFIED CompanyLifecycle = 0
	CompanyLifecycle_COMPANY_LIFECYCLE_ACTIVE      CompanyLifecycle = 1
	CompanyLifecycle_COMPANY_LIFECYCLE_BLOCKED     CompanyLifecycle = 2
)

var (
	CompanyLifecycle_name = map[int32]string{
		0: "COMPANY_LIFECYCLE_UNSPECIFIED",
		1: "COMPANY_LIFECYCLE_ACTIVE",
		2: "COMPANY_LIFECYCLE_BLOCKED",
	}
	CompanyLifecycle_value = map[string]int32{
		"COMPANY_LIFECYCLE_UNSPECIFIED": 0,
		"COMPANY_LIFECYCLE_ACTIVE":      1,
		"COMPANY_LIFECYCLE_BLOCKED":     2,
	}
)

func (x CompanyLifecycle) Enum() *CompanyLifecycle {
	p := new(CompanyLifecycle)
	*p = x
	return p
}

func (x CompanyLifecycle) String() string {
	return protoimpl.X.EnumStringOf(x.Descriptor(), protoreflect.EnumNumber(x))
}

func (CompanyLifecycle) Descriptor() protoreflect.EnumDescriptor {
	return file_careeria_company_v1_company_proto_enumTypes[0].Descriptor()
}

func (CompanyLifecycle) Type() protoreflect.EnumType {
	return &file_careeria_company_v1_company_proto_enumTypes[0]
}

func (x CompanyLifecycle) Number() protoreflect.EnumNumber {
	return protoreflect.EnumNumber(x)
}

func (CompanyLifecycle) EnumDescriptor() ([]byte, []int) {
	return file_careeria_company_v1_company_proto_rawDescGZIP(), []int{0}
}

type VerificationState int32

const (
	VerificationState_VERIFICATION_STATE_UNSPECIFIED VerificationState = 0
	VerificationState_VERIFICATION_STATE_UNVERIFIED  VerificationState = 1
	VerificationState_VERIFICATION_STATE_PENDING     VerificationState = 2
	VerificationState_VERIFICATION_STATE_VERIFIED    VerificationState = 3
	VerificationState_VERIFICATION_STATE_REJECTED    VerificationState = 4
)

var (
	VerificationState_name = map[int32]string{
		0: "VERIFICATION_STATE_UNSPECIFIED",
		1: "VERIFICATION_STATE_UNVERIFIED",
		2: "VERIFICATION_STATE_PENDING",
		3: "VERIFICATION_STATE_VERIFIED",
		4: "VERIFICATION_STATE_REJECTED",
	}
	VerificationState_value = map[string]int32{
		"VERIFICATION_STATE_UNSPECIFIED": 0,
		"VERIFICATION_STATE_UNVERIFIED":  1,
		"VERIFICATION_STATE_PENDING":     2,
		"VERIFICATION_STATE_VERIFIED":    3,
		"VERIFICATION_STATE_REJECTED":    4,
	}
)

func (x VerificationState) Enum() *VerificationState {
	p := new(VerificationState)
	*p = x
	return p
}

func (x VerificationState) String() string {
	return protoimpl.X.EnumStringOf(x.Descriptor(), protoreflect.EnumNumber(x))
}

func (VerificationState) Descriptor() protoreflect.EnumDescriptor {
	return file_careeria_company_v1_company_proto_enumTypes[1].Descriptor()
}

func (VerificationState) Type() protoreflect.EnumType {
	return &file_careeria_company_v1_company_proto_enumTypes[1]
}

func (x VerificationState) Number() protoreflect.EnumNumber {
	return protoreflect.EnumNumber(x)
}

func (VerificationState) EnumDescriptor() ([]byte, []int) {
	return file_careeria_company_v1_company_proto_rawDescGZIP(), []int{1}
}

type MemberRole int32

const (
	MemberRole_MEMBER_ROLE_UNSPECIFIED    MemberRole = 0
	MemberRole_MEMBER_ROLE_OWNER          MemberRole = 1
	MemberRole_MEMBER_ROLE_ADMIN          MemberRole = 2
	MemberRole_MEMBER_ROLE_RECRUITER      MemberRole = 3
	MemberRole_MEMBER_ROLE_HIRING_MANAGER MemberRole = 4
)

var (
	MemberRole_name = map[int32]string{
		0: "MEMBER_ROLE_UNSPECIFIED",
		1: "MEMBER_ROLE_OWNER",
		2: "MEMBER_ROLE_ADMIN",
		3: "MEMBER_ROLE_RECRUITER",
		4: "MEMBER_ROLE_HIRING_MANAGER",
	}
	MemberRole_value = map[string]int32{
		"MEMBER_ROLE_UNSPECIFIED":    0,
		"MEMBER_ROLE_OWNER":          1,
		"MEMBER_ROLE_ADMIN":          2,
		"MEMBER_ROLE_RECRUITER":      3,
		"MEMBER_ROLE_HIRING_MANAGER": 4,
	}
)

func (x MemberRole) Enum() *MemberRole {
	p := new(MemberRole)
	*p = x
	return p
}

func (x MemberRole) String() string {
	return protoimpl.X.EnumStringOf(x.Descriptor(), protoreflect.EnumNumber(x))
}

func (MemberRole) Descriptor() protoreflect.EnumDescriptor {
	return file_careeria_company_v1_company_proto_enumTypes[2].Descriptor()
}

func (MemberRole) Type() protoreflect.EnumType {
	return &file_careeria_company_v1_company_proto_enumTypes[2]
}

func (x MemberRole) Number() protoreflect.EnumNumber {
	return protoreflect.EnumNumber(x)
}

func (MemberRole) EnumDescriptor() ([]byte, []int) {
	return file_careeria_company_v1_company_proto_rawDescGZIP(), []int{2}
}

type MemberStatus int32

const (
	MemberStatus_MEMBER_STATUS_UNSPECIFIED MemberStatus = 0
	MemberStatus_MEMBER_STATUS_ACTIVE      MemberStatus = 1
	MemberStatus_MEMBER_STATUS_SUSPENDED   MemberStatus = 2
	MemberStatus_MEMBER_STATUS_REMOVED     MemberStatus = 3
)

var (
	MemberStatus_name = map[int32]string{
		0: "MEMBER_STATUS_UNSPECIFIED",
		1: "MEMBER_STATUS_ACTIVE",
		2: "MEMBER_STATUS_SUSPENDED",
		3: "MEMBER_STATUS_REMOVED",
	}
	MemberStatus_value = map[string]int32{
		"MEMBER_STATUS_UNSPECIFIED": 0,
		"MEMBER_STATUS_ACTIVE":      1,
		"MEMBER_STATUS_SUSPENDED":   2,
		"MEMBER_STATUS_REMOVED":     3,
	}
)

func (x MemberStatus) Enum() *MemberStatus {
	p := new(MemberStatus)
	*p = x
	return p
}

func (x MemberStatus) String() string {
	return protoimpl.X.EnumStringOf(x.Descriptor(), protoreflect.EnumNumber(x))
}

func (MemberStatus) Descriptor() protoreflect.EnumDescriptor {
	return file_careeria_company_v1_company_proto_enumTypes[3].Descriptor()
}

func (MemberStatus) Type() protoreflect.EnumType {
	return &file_careeria_company_v1_company_proto_enumTypes[3]
}

func (x MemberStatus) Number() protoreflect.EnumNumber {
	return protoreflect.EnumNumber(x)
}

func (MemberStatus) EnumDescriptor() ([]byte, []int) {
	return file_careeria_company_v1_company_proto_rawDescGZIP(), []int{3}
}

type InvitationStatus int32

const (
	InvitationStatus_INVITATION_STATUS_UNSPECIFIED InvitationStatus = 0
	InvitationStatus_INVITATION_STATUS_PENDING     InvitationStatus = 1
	InvitationStatus_INVITATION_STATUS_ACCEPTED    InvitationStatus = 2
	InvitationStatus_INVITATION_STATUS_REVOKED     InvitationStatus = 3
	InvitationStatus_INVITATION_STATUS_EXPIRED     InvitationStatus = 4
)

var (
	InvitationStatus_name = map[int32]string{
		0: "INVITATION_STATUS_UNSPECIFIED",
		1: "INVITATION_STATUS_PENDING",
		2: "INVITATION_STATUS_ACCEPTED",
		3: "INVITATION_STATUS_REVOKED",
		4: "INVITATION_STATUS_EXPIRED",
	}
	InvitationStatus_value = map[string]int32{
		"INVITATION_STATUS_UNSPECIFIED": 0,
		"INVITATION_STATUS_PENDING":     1,
		"INVITATION_STATUS_ACCEPTED":    2,
		"INVITATION_STATUS_REVOKED":     3,
		"INVITATION_STATUS_EXPIRED":     4,
	}
)

func (x InvitationStatus) Enum() *InvitationStatus {
	p := new(InvitationStatus)
	*p = x
	return p
}

func (x InvitationStatus) String() string {
	return protoimpl.X.EnumStringOf(x.Descriptor(), protoreflect.EnumNumber(x))
}

func (InvitationStatus) Descriptor() protoreflect.EnumDescriptor {
	return file_careeria_company_v1_company_proto_enumTypes[4].Descriptor()
}

func (InvitationStatus) Type() protoreflect.EnumType {
	return &file_careeria_company_v1_company_proto_enumTypes[4]
}

func (x InvitationStatus) Number() protoreflect.EnumNumber {
	return protoreflect.EnumNumber(x)
}

func (InvitationStatus) EnumDescriptor() ([]byte, []int) {
	return file_careeria_company_v1_company_proto_rawDescGZIP(), []int{4}
}

type VerificationRequestStatus int32

const (
	VerificationRequestStatus_VERIFICATION_REQUEST_STATUS_UNSPECIFIED VerificationRequestStatus = 0
	VerificationRequestStatus_VERIFICATION_REQUEST_STATUS_PENDING     VerificationRequestStatus = 1
	VerificationRequestStatus_VERIFICATION_REQUEST_STATUS_APPROVED    VerificationRequestStatus = 2
	VerificationRequestStatus_VERIFICATION_REQUEST_STATUS_REJECTED    VerificationRequestStatus = 3
	VerificationRequestStatus_VERIFICATION_REQUEST_STATUS_CANCELLED   VerificationRequestStatus = 4
	VerificationRequestStatus_VERIFICATION_REQUEST_STATUS_SUPERSEDED  VerificationRequestStatus = 5
)

var (
	VerificationRequestStatus_name = map[int32]string{
		0: "VERIFICATION_REQUEST_STATUS_UNSPECIFIED",
		1: "VERIFICATION_REQUEST_STATUS_PENDING",
		2: "VERIFICATION_REQUEST_STATUS_APPROVED",
		3: "VERIFICATION_REQUEST_STATUS_REJECTED",
		4: "VERIFICATION_REQUEST_STATUS_CANCELLED",
		5: "VERIFICATION_REQUEST_STATUS_SUPERSEDED",
	}
	VerificationRequestStatus_value = map[string]int32{
		"VERIFICATION_REQUEST_STATUS_UNSPECIFIED": 0,
		"VERIFICATION_REQUEST_STATUS_PENDING":     1,
		"VERIFICATION_REQUEST_STATUS_APPROVED":    2,
		"VERIFICATION_REQUEST_STATUS_REJECTED":    3,
		"VERIFICATION_REQUEST_STATUS_CANCELLED":   4,
		"VERIFICATION_REQUEST_STATUS_SUPERSEDED":  5,
	}
)

func (x VerificationRequestStatus) Enum() *VerificationRequestStatus {
	p := new(VerificationRequestStatus)
	*p = x
	return p
}

func (x VerificationRequestStatus) String() string {
	return protoimpl.X.EnumStringOf(x.Descriptor(), protoreflect.EnumNumber(x))
}

func (VerificationRequestStatus) Descriptor() protoreflect.EnumDescriptor {
	return file_careeria_company_v1_company_proto_enumTypes[5].Descriptor()
}

func (VerificationRequestStatus) Type() protoreflect.EnumType {
	return &file_careeria_company_v1_company_proto_enumTypes[5]
}

func (x VerificationRequestStatus) Number() protoreflect.EnumNumber {
	return protoreflect.EnumNumber(x)
}

func (VerificationRequestStatus) EnumDescriptor() ([]byte, []int) {
	return file_careeria_company_v1_company_proto_rawDescGZIP(), []int{5}
}

type VerificationDecision int32

const (
	VerificationDecision_VERIFICATION_DECISION_UNSPECIFIED VerificationDecision = 0
	VerificationDecision_VERIFICATION_DECISION_APPROVE     VerificationDecision = 1
	VerificationDecision_VERIFICATION_DECISION_REJECT      VerificationDecision = 2
)

var (
	VerificationDecision_name = map[int32]string{
		0: "VERIFICATION_DECISION_UNSPECIFIED",
		1: "VERIFICATION_DECISION_APPROVE",
		2: "VERIFICATION_DECISION_REJECT",
	}
	VerificationDecision_value = map[string]int32{
		"VERIFICATION_DECISION_UNSPECIFIED": 0,
		"VERIFICATION_DECISION_APPROVE":     1,
		"VERIFICATION_DECISION_REJECT":      2,
	}
)

func (x VerificationDecision) Enum() *VerificationDecision {
	p := new(VerificationDecision)
	*p = x
	return p
}

func (x VerificationDecision) String() string {
	return protoimpl.X.EnumStringOf(x.Descriptor(), protoreflect.EnumNumber(x))
}

func (VerificationDecision) Descriptor() protoreflect.EnumDescriptor {
	return file_careeria_company_v1_company_proto_enumTypes[6].Descriptor()
}

func (VerificationDecision) Type() protoreflect.EnumType {
	return &file_careeria_company_v1_company_proto_enumTypes[6]
}

func (x VerificationDecision) Number() protoreflect.EnumNumber {
	return protoreflect.EnumNumber(x)
}

func (VerificationDecision) EnumDescriptor() ([]byte, []int) {
	return file_careeria_company_v1_company_proto_rawDescGZIP(), []int{6}
}

type RegistrationDetails struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	LegalName     string                 `protobuf:"bytes,1,opt,name=legal_name,json=legalName,proto3" json:"legal_name,omitempty"`
	Country       string                 `protobuf:"bytes,2,opt,name=country,proto3" json:"country,omitempty"`
	Number        string                 `protobuf:"bytes,3,opt,name=number,proto3" json:"number,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *RegistrationDetails) Reset() {
	*x = RegistrationDetails{}
	mi := &file_careeria_company_v1_company_proto_msgTypes[0]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *RegistrationDetails) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*RegistrationDetails) ProtoMessage() {}

func (x *RegistrationDetails) ProtoReflect() protoreflect.Message {
	mi := &file_careeria_company_v1_company_proto_msgTypes[0]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*RegistrationDetails) Descriptor() ([]byte, []int) {
	return file_careeria_company_v1_company_proto_rawDescGZIP(), []int{0}
}

func (x *RegistrationDetails) GetLegalName() string {
	if x != nil {
		return x.LegalName
	}
	return ""
}

func (x *RegistrationDetails) GetCountry() string {
	if x != nil {
		return x.Country
	}
	return ""
}

func (x *RegistrationDetails) GetNumber() string {
	if x != nil {
		return x.Number
	}
	return ""
}

type CompanyDetails struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	Name          string                 `protobuf:"bytes,1,opt,name=name,proto3" json:"name,omitempty"`
	Description   string                 `protobuf:"bytes,2,opt,name=description,proto3" json:"description,omitempty"`
	WebsiteUrl    string                 `protobuf:"bytes,3,opt,name=website_url,json=websiteUrl,proto3" json:"website_url,omitempty"`
	Registration  *RegistrationDetails   `protobuf:"bytes,4,opt,name=registration,proto3" json:"registration,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *CompanyDetails) Reset() {
	*x = CompanyDetails{}
	mi := &file_careeria_company_v1_company_proto_msgTypes[1]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *CompanyDetails) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*CompanyDetails) ProtoMessage() {}

func (x *CompanyDetails) ProtoReflect() protoreflect.Message {
	mi := &file_careeria_company_v1_company_proto_msgTypes[1]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*CompanyDetails) Descriptor() ([]byte, []int) {
	return file_careeria_company_v1_company_proto_rawDescGZIP(), []int{1}
}

func (x *CompanyDetails) GetName() string {
	if x != nil {
		return x.Name
	}
	return ""
}

func (x *CompanyDetails) GetDescription() string {
	if x != nil {
		return x.Description
	}
	return ""
}

func (x *CompanyDetails) GetWebsiteUrl() string {
	if x != nil {
		return x.WebsiteUrl
	}
	return ""
}

func (x *CompanyDetails) GetRegistration() *RegistrationDetails {
	if x != nil {
		return x.Registration
	}
	return nil
}

type CompanyBlock struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	BlockedBy     string                 `protobuf:"bytes,1,opt,name=blocked_by,json=blockedBy,proto3" json:"blocked_by,omitempty"`
	BlockedAt     *timestamppb.Timestamp `protobuf:"bytes,2,opt,name=blocked_at,json=blockedAt,proto3" json:"blocked_at,omitempty"`
	Reason        string                 `protobuf:"bytes,3,opt,name=reason,proto3" json:"reason,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *CompanyBlock) Reset() {
	*x = CompanyBlock{}
	mi := &file_careeria_company_v1_company_proto_msgTypes[2]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *CompanyBlock) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*CompanyBlock) ProtoMessage() {}

func (x *CompanyBlock) ProtoReflect() protoreflect.Message {
	mi := &file_careeria_company_v1_company_proto_msgTypes[2]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*CompanyBlock) Descriptor() ([]byte, []int) {
	return file_careeria_company_v1_company_proto_rawDescGZIP(), []int{2}
}

func (x *CompanyBlock) GetBlockedBy() string {
	if x != nil {
		return x.BlockedBy
	}
	return ""
}

func (x *CompanyBlock) GetBlockedAt() *timestamppb.Timestamp {
	if x != nil {
		return x.BlockedAt
	}
	return nil
}

func (x *CompanyBlock) GetReason() string {
	if x != nil {
		return x.Reason
	}
	return ""
}

type Company struct {
	state                       protoimpl.MessageState `protogen:"open.v1"`
	Id                          string                 `protobuf:"bytes,1,opt,name=id,proto3" json:"id,omitempty"`
	Details                     *CompanyDetails        `protobuf:"bytes,2,opt,name=details,proto3" json:"details,omitempty"`
	Lifecycle                   CompanyLifecycle       `protobuf:"varint,3,opt,name=lifecycle,proto3,enum=careeria.company.v1.CompanyLifecycle" json:"lifecycle,omitempty"`
	VerificationState           VerificationState      `protobuf:"varint,4,opt,name=verification_state,json=verificationState,proto3,enum=careeria.company.v1.VerificationState" json:"verification_state,omitempty"`
	VerifiedAt                  *timestamppb.Timestamp `protobuf:"bytes,5,opt,name=verified_at,json=verifiedAt,proto3" json:"verified_at,omitempty"`
	Block                       *CompanyBlock          `protobuf:"bytes,6,opt,name=block,proto3" json:"block,omitempty"`
	Version                     int64                  `protobuf:"varint,7,opt,name=version,proto3" json:"version,omitempty"`
	CreatedAt                   *timestamppb.Timestamp `protobuf:"bytes,8,opt,name=created_at,json=createdAt,proto3" json:"created_at,omitempty"`
	UpdatedAt                   *timestamppb.Timestamp `protobuf:"bytes,9,opt,name=updated_at,json=updatedAt,proto3" json:"updated_at,omitempty"`
	LatestVerificationRequestId string                 `protobuf:"bytes,10,opt,name=latest_verification_request_id,json=latestVerificationRequestId,proto3" json:"latest_verification_request_id,omitempty"`
	unknownFields               protoimpl.UnknownFields
	sizeCache                   protoimpl.SizeCache
}

func (x *Company) Reset() {
	*x = Company{}
	mi := &file_careeria_company_v1_company_proto_msgTypes[3]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *Company) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*Company) ProtoMessage() {}

func (x *Company) ProtoReflect() protoreflect.Message {
	mi := &file_careeria_company_v1_company_proto_msgTypes[3]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*Company) Descriptor() ([]byte, []int) {
	return file_careeria_company_v1_company_proto_rawDescGZIP(), []int{3}
}

func (x *Company) GetId() string {
	if x != nil {
		return x.Id
	}
	return ""
}

func (x *Company) GetDetails() *CompanyDetails {
	if x != nil {
		return x.Details
	}
	return nil
}

func (x *Company) GetLifecycle() CompanyLifecycle {
	if x != nil {
		return x.Lifecycle
	}
	return CompanyLifecycle_COMPANY_LIFECYCLE_UNSPECIFIED
}

func (x *Company) GetVerificationState() VerificationState {
	if x != nil {
		return x.VerificationState
	}
	return VerificationState_VERIFICATION_STATE_UNSPECIFIED
}

func (x *Company) GetVerifiedAt() *timestamppb.Timestamp {
	if x != nil {
		return x.VerifiedAt
	}
	return nil
}

func (x *Company) GetBlock() *CompanyBlock {
	if x != nil {
		return x.Block
	}
	return nil
}

func (x *Company) GetVersion() int64 {
	if x != nil {
		return x.Version
	}
	return 0
}

func (x *Company) GetCreatedAt() *timestamppb.Timestamp {
	if x != nil {
		return x.CreatedAt
	}
	return nil
}

func (x *Company) GetUpdatedAt() *timestamppb.Timestamp {
	if x != nil {
		return x.UpdatedAt
	}
	return nil
}

func (x *Company) GetLatestVerificationRequestId() string {
	if x != nil {
		return x.LatestVerificationRequestId
	}
	return ""
}

type Member struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	Id            string                 `protobuf:"bytes,1,opt,name=id,proto3" json:"id,omitempty"`
	CompanyId     string                 `protobuf:"bytes,2,opt,name=company_id,json=companyId,proto3" json:"company_id,omitempty"`
	IdentityId    string                 `protobuf:"bytes,3,opt,name=identity_id,json=identityId,proto3" json:"identity_id,omitempty"`
	Role          MemberRole             `protobuf:"varint,4,opt,name=role,proto3,enum=careeria.company.v1.MemberRole" json:"role,omitempty"`
	Status        MemberStatus           `protobuf:"varint,5,opt,name=status,proto3,enum=careeria.company.v1.MemberStatus" json:"status,omitempty"`
	Version       int64                  `protobuf:"varint,6,opt,name=version,proto3" json:"version,omitempty"`
	CreatedAt     *timestamppb.Timestamp `protobuf:"bytes,7,opt,name=created_at,json=createdAt,proto3" json:"created_at,omitempty"`
	UpdatedAt     *timestamppb.Timestamp `protobuf:"bytes,8,opt,name=updated_at,json=updatedAt,proto3" json:"updated_at,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *Member) Reset() {
	*x = Member{}
	mi := &file_careeria_company_v1_company_proto_msgTypes[4]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *Member) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*Member) ProtoMessage() {}

func (x *Member) ProtoReflect() protoreflect.Message {
	mi := &file_careeria_company_v1_company_proto_msgTypes[4]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*Member) Descriptor() ([]byte, []int) {
	return file_careeria_company_v1_company_proto_rawDescGZIP(), []int{4}
}

func (x *Member) GetId() string {
	if x != nil {
		return x.Id
	}
	return ""
}

func (x *Member) GetCompanyId() string {
	if x != nil {
		return x.CompanyId
	}
	return ""
}

func (x *Member) GetIdentityId() string {
	if x != nil {
		return x.IdentityId
	}
	return ""
}

func (x *Member) GetRole() MemberRole {
	if x != nil {
		return x.Role
	}
	return MemberRole_MEMBER_ROLE_UNSPECIFIED
}

func (x *Member) GetStatus() MemberStatus {
	if x != nil {
		return x.Status
	}
	return MemberStatus_MEMBER_STATUS_UNSPECIFIED
}

func (x *Member) GetVersion() int64 {
	if x != nil {
		return x.Version
	}
	return 0
}

func (x *Member) GetCreatedAt() *timestamppb.Timestamp {
	if x != nil {
		return x.CreatedAt
	}
	return nil
}

func (x *Member) GetUpdatedAt() *timestamppb.Timestamp {
	if x != nil {
		return x.UpdatedAt
	}
	return nil
}

type Invitation struct {
	state             protoimpl.MessageState `protogen:"open.v1"`
	Id                string                 `protobuf:"bytes,1,opt,name=id,proto3" json:"id,omitempty"`
	CompanyId         string                 `protobuf:"bytes,2,opt,name=company_id,json=companyId,proto3" json:"company_id,omitempty"`
	InviteeIdentityId string                 `protobuf:"bytes,3,opt,name=invitee_identity_id,json=inviteeIdentityId,proto3" json:"invitee_identity_id,omitempty"`
	ProposedRole      MemberRole             `protobuf:"varint,4,opt,name=proposed_role,json=proposedRole,proto3,enum=careeria.company.v1.MemberRole" json:"proposed_role,omitempty"`
	Status            InvitationStatus       `protobuf:"varint,5,opt,name=status,proto3,enum=careeria.company.v1.InvitationStatus" json:"status,omitempty"`
	InvitedBy         string                 `protobuf:"bytes,6,opt,name=invited_by,json=invitedBy,proto3" json:"invited_by,omitempty"`
	ExpiresAt         *timestamppb.Timestamp `protobuf:"bytes,7,opt,name=expires_at,json=expiresAt,proto3" json:"expires_at,omitempty"`
	AcceptedAt        *timestamppb.Timestamp `protobuf:"bytes,8,opt,name=accepted_at,json=acceptedAt,proto3" json:"accepted_at,omitempty"`
	Version           int64                  `protobuf:"varint,9,opt,name=version,proto3" json:"version,omitempty"`
	CreatedAt         *timestamppb.Timestamp `protobuf:"bytes,10,opt,name=created_at,json=createdAt,proto3" json:"created_at,omitempty"`
	UpdatedAt         *timestamppb.Timestamp `protobuf:"bytes,11,opt,name=updated_at,json=updatedAt,proto3" json:"updated_at,omitempty"`
	unknownFields     protoimpl.UnknownFields
	sizeCache         protoimpl.SizeCache
}

func (x *Invitation) Reset() {
	*x = Invitation{}
	mi := &file_careeria_company_v1_company_proto_msgTypes[5]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *Invitation) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*Invitation) ProtoMessage() {}

func (x *Invitation) ProtoReflect() protoreflect.Message {
	mi := &file_careeria_company_v1_company_proto_msgTypes[5]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*Invitation) Descriptor() ([]byte, []int) {
	return file_careeria_company_v1_company_proto_rawDescGZIP(), []int{5}
}

func (x *Invitation) GetId() string {
	if x != nil {
		return x.Id
	}
	return ""
}

func (x *Invitation) GetCompanyId() string {
	if x != nil {
		return x.CompanyId
	}
	return ""
}

func (x *Invitation) GetInviteeIdentityId() string {
	if x != nil {
		return x.InviteeIdentityId
	}
	return ""
}

func (x *Invitation) GetProposedRole() MemberRole {
	if x != nil {
		return x.ProposedRole
	}
	return MemberRole_MEMBER_ROLE_UNSPECIFIED
}

func (x *Invitation) GetStatus() InvitationStatus {
	if x != nil {
		return x.Status
	}
	return InvitationStatus_INVITATION_STATUS_UNSPECIFIED
}

func (x *Invitation) GetInvitedBy() string {
	if x != nil {
		return x.InvitedBy
	}
	return ""
}

func (x *Invitation) GetExpiresAt() *timestamppb.Timestamp {
	if x != nil {
		return x.ExpiresAt
	}
	return nil
}

func (x *Invitation) GetAcceptedAt() *timestamppb.Timestamp {
	if x != nil {
		return x.AcceptedAt
	}
	return nil
}

func (x *Invitation) GetVersion() int64 {
	if x != nil {
		return x.Version
	}
	return 0
}

func (x *Invitation) GetCreatedAt() *timestamppb.Timestamp {
	if x != nil {
		return x.CreatedAt
	}
	return nil
}

func (x *Invitation) GetUpdatedAt() *timestamppb.Timestamp {
	if x != nil {
		return x.UpdatedAt
	}
	return nil
}

type VerificationRequest struct {
	state                 protoimpl.MessageState    `protogen:"open.v1"`
	Id                    string                    `protobuf:"bytes,1,opt,name=id,proto3" json:"id,omitempty"`
	CompanyId             string                    `protobuf:"bytes,2,opt,name=company_id,json=companyId,proto3" json:"company_id,omitempty"`
	SubmittedBy           string                    `protobuf:"bytes,3,opt,name=submitted_by,json=submittedBy,proto3" json:"submitted_by,omitempty"`
	Ordinal               int64                     `protobuf:"varint,4,opt,name=ordinal,proto3" json:"ordinal,omitempty"`
	Status                VerificationRequestStatus `protobuf:"varint,5,opt,name=status,proto3,enum=careeria.company.v1.VerificationRequestStatus" json:"status,omitempty"`
	SubmittedRegistration *RegistrationDetails      `protobuf:"bytes,6,opt,name=submitted_registration,json=submittedRegistration,proto3" json:"submitted_registration,omitempty"`
	SubmittedAt           *timestamppb.Timestamp    `protobuf:"bytes,7,opt,name=submitted_at,json=submittedAt,proto3" json:"submitted_at,omitempty"`
	DecidedBy             string                    `protobuf:"bytes,8,opt,name=decided_by,json=decidedBy,proto3" json:"decided_by,omitempty"`
	DecidedAt             *timestamppb.Timestamp    `protobuf:"bytes,9,opt,name=decided_at,json=decidedAt,proto3" json:"decided_at,omitempty"`
	DecisionReason        string                    `protobuf:"bytes,10,opt,name=decision_reason,json=decisionReason,proto3" json:"decision_reason,omitempty"`
	Version               int64                     `protobuf:"varint,11,opt,name=version,proto3" json:"version,omitempty"`
	unknownFields         protoimpl.UnknownFields
	sizeCache             protoimpl.SizeCache
}

func (x *VerificationRequest) Reset() {
	*x = VerificationRequest{}
	mi := &file_careeria_company_v1_company_proto_msgTypes[6]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *VerificationRequest) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*VerificationRequest) ProtoMessage() {}

func (x *VerificationRequest) ProtoReflect() protoreflect.Message {
	mi := &file_careeria_company_v1_company_proto_msgTypes[6]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*VerificationRequest) Descriptor() ([]byte, []int) {
	return file_careeria_company_v1_company_proto_rawDescGZIP(), []int{6}
}

func (x *VerificationRequest) GetId() string {
	if x != nil {
		return x.Id
	}
	return ""
}

func (x *VerificationRequest) GetCompanyId() string {
	if x != nil {
		return x.CompanyId
	}
	return ""
}

func (x *VerificationRequest) GetSubmittedBy() string {
	if x != nil {
		return x.SubmittedBy
	}
	return ""
}

func (x *VerificationRequest) GetOrdinal() int64 {
	if x != nil {
		return x.Ordinal
	}
	return 0
}

func (x *VerificationRequest) GetStatus() VerificationRequestStatus {
	if x != nil {
		return x.Status
	}
	return VerificationRequestStatus_VERIFICATION_REQUEST_STATUS_UNSPECIFIED
}

func (x *VerificationRequest) GetSubmittedRegistration() *RegistrationDetails {
	if x != nil {
		return x.SubmittedRegistration
	}
	return nil
}

func (x *VerificationRequest) GetSubmittedAt() *timestamppb.Timestamp {
	if x != nil {
		return x.SubmittedAt
	}
	return nil
}

func (x *VerificationRequest) GetDecidedBy() string {
	if x != nil {
		return x.DecidedBy
	}
	return ""
}

func (x *VerificationRequest) GetDecidedAt() *timestamppb.Timestamp {
	if x != nil {
		return x.DecidedAt
	}
	return nil
}

func (x *VerificationRequest) GetDecisionReason() string {
	if x != nil {
		return x.DecisionReason
	}
	return ""
}

func (x *VerificationRequest) GetVersion() int64 {
	if x != nil {
		return x.Version
	}
	return 0
}

var File_careeria_company_v1_company_proto protoreflect.FileDescriptor

const file_careeria_company_v1_company_proto_rawDesc = "" +
	"\n" +
	"!careeria/company/v1/company.proto\x12\x13careeria.company.v1\x1a\x1fgoogle/protobuf/timestamp.proto\"f\n" +
	"\x13RegistrationDetails\x12\x1d\n" +
	"\n" +
	"legal_name\x18\x01 \x01(\tR\tlegalName\x12\x18\n" +
	"\acountry\x18\x02 \x01(\tR\acountry\x12\x16\n" +
	"\x06number\x18\x03 \x01(\tR\x06number\"\xb5\x01\n" +
	"\x0eCompanyDetails\x12\x12\n" +
	"\x04name\x18\x01 \x01(\tR\x04name\x12 \n" +
	"\vdescription\x18\x02 \x01(\tR\vdescription\x12\x1f\n" +
	"\vwebsite_url\x18\x03 \x01(\tR\n" +
	"websiteUrl\x12L\n" +
	"\fregistration\x18\x04 \x01(\v2(.careeria.company.v1.RegistrationDetailsR\fregistration\"\x80\x01\n" +
	"\fCompanyBlock\x12\x1d\n" +
	"\n" +
	"blocked_by\x18\x01 \x01(\tR\tblockedBy\x129\n" +
	"\n" +
	"blocked_at\x18\x02 \x01(\v2\x1a.google.protobuf.TimestampR\tblockedAt\x12\x16\n" +
	"\x06reason\x18\x03 \x01(\tR\x06reason\"\xbf\x04\n" +
	"\aCompany\x12\x0e\n" +
	"\x02id\x18\x01 \x01(\tR\x02id\x12=\n" +
	"\adetails\x18\x02 \x01(\v2#.careeria.company.v1.CompanyDetailsR\adetails\x12C\n" +
	"\tlifecycle\x18\x03 \x01(\x0e2%.careeria.company.v1.CompanyLifecycleR\tlifecycle\x12U\n" +
	"\x12verification_state\x18\x04 \x01(\x0e2&.careeria.company.v1.VerificationStateR\x11verificationState\x12;\n" +
	"\vverified_at\x18\x05 \x01(\v2\x1a.google.protobuf.TimestampR\n" +
	"verifiedAt\x127\n" +
	"\x05block\x18\x06 \x01(\v2!.careeria.company.v1.CompanyBlockR\x05block\x12\x18\n" +
	"\aversion\x18\a \x01(\x03R\aversion\x129\n" +
	"\n" +
	"created_at\x18\b \x01(\v2\x1a.google.protobuf.TimestampR\tcreatedAt\x129\n" +
	"\n" +
	"updated_at\x18\t \x01(\v2\x1a.google.protobuf.TimestampR\tupdatedAt\x12C\n" +
	"\x1elatest_verification_request_id\x18\n" +
	" \x01(\tR\x1blatestVerificationRequestId\"\xd8\x02\n" +
	"\x06Member\x12\x0e\n" +
	"\x02id\x18\x01 \x01(\tR\x02id\x12\x1d\n" +
	"\n" +
	"company_id\x18\x02 \x01(\tR\tcompanyId\x12\x1f\n" +
	"\videntity_id\x18\x03 \x01(\tR\n" +
	"identityId\x123\n" +
	"\x04role\x18\x04 \x01(\x0e2\x1f.careeria.company.v1.MemberRoleR\x04role\x129\n" +
	"\x06status\x18\x05 \x01(\x0e2!.careeria.company.v1.MemberStatusR\x06status\x12\x18\n" +
	"\aversion\x18\x06 \x01(\x03R\aversion\x129\n" +
	"\n" +
	"created_at\x18\a \x01(\v2\x1a.google.protobuf.TimestampR\tcreatedAt\x129\n" +
	"\n" +
	"updated_at\x18\b \x01(\v2\x1a.google.protobuf.TimestampR\tupdatedAt\"\x97\x04\n" +
	"\n" +
	"Invitation\x12\x0e\n" +
	"\x02id\x18\x01 \x01(\tR\x02id\x12\x1d\n" +
	"\n" +
	"company_id\x18\x02 \x01(\tR\tcompanyId\x12.\n" +
	"\x13invitee_identity_id\x18\x03 \x01(\tR\x11inviteeIdentityId\x12D\n" +
	"\rproposed_role\x18\x04 \x01(\x0e2\x1f.careeria.company.v1.MemberRoleR\fproposedRole\x12=\n" +
	"\x06status\x18\x05 \x01(\x0e2%.careeria.company.v1.InvitationStatusR\x06status\x12\x1d\n" +
	"\n" +
	"invited_by\x18\x06 \x01(\tR\tinvitedBy\x129\n" +
	"\n" +
	"expires_at\x18\a \x01(\v2\x1a.google.protobuf.TimestampR\texpiresAt\x12;\n" +
	"\vaccepted_at\x18\b \x01(\v2\x1a.google.protobuf.TimestampR\n" +
	"acceptedAt\x12\x18\n" +
	"\aversion\x18\t \x01(\x03R\aversion\x129\n" +
	"\n" +
	"created_at\x18\n" +
	" \x01(\v2\x1a.google.protobuf.TimestampR\tcreatedAt\x129\n" +
	"\n" +
	"updated_at\x18\v \x01(\v2\x1a.google.protobuf.TimestampR\tupdatedAt\"\x86\x04\n" +
	"\x13VerificationRequest\x12\x0e\n" +
	"\x02id\x18\x01 \x01(\tR\x02id\x12\x1d\n" +
	"\n" +
	"company_id\x18\x02 \x01(\tR\tcompanyId\x12!\n" +
	"\fsubmitted_by\x18\x03 \x01(\tR\vsubmittedBy\x12\x18\n" +
	"\aordinal\x18\x04 \x01(\x03R\aordinal\x12F\n" +
	"\x06status\x18\x05 \x01(\x0e2..careeria.company.v1.VerificationRequestStatusR\x06status\x12_\n" +
	"\x16submitted_registration\x18\x06 \x01(\v2(.careeria.company.v1.RegistrationDetailsR\x15submittedRegistration\x12=\n" +
	"\fsubmitted_at\x18\a \x01(\v2\x1a.google.protobuf.TimestampR\vsubmittedAt\x12\x1d\n" +
	"\n" +
	"decided_by\x18\b \x01(\tR\tdecidedBy\x129\n" +
	"\n" +
	"decided_at\x18\t \x01(\v2\x1a.google.protobuf.TimestampR\tdecidedAt\x12'\n" +
	"\x0fdecision_reason\x18\n" +
	" \x01(\tR\x0edecisionReason\x12\x18\n" +
	"\aversion\x18\v \x01(\x03R\aversion*r\n" +
	"\x10CompanyLifecycle\x12!\n" +
	"\x1dCOMPANY_LIFECYCLE_UNSPECIFIED\x10\x00\x12\x1c\n" +
	"\x18COMPANY_LIFECYCLE_ACTIVE\x10\x01\x12\x1d\n" +
	"\x19COMPANY_LIFECYCLE_BLOCKED\x10\x02*\xbc\x01\n" +
	"\x11VerificationState\x12\"\n" +
	"\x1eVERIFICATION_STATE_UNSPECIFIED\x10\x00\x12!\n" +
	"\x1dVERIFICATION_STATE_UNVERIFIED\x10\x01\x12\x1e\n" +
	"\x1aVERIFICATION_STATE_PENDING\x10\x02\x12\x1f\n" +
	"\x1bVERIFICATION_STATE_VERIFIED\x10\x03\x12\x1f\n" +
	"\x1bVERIFICATION_STATE_REJECTED\x10\x04*\x92\x01\n" +
	"\n" +
	"MemberRole\x12\x1b\n" +
	"\x17MEMBER_ROLE_UNSPECIFIED\x10\x00\x12\x15\n" +
	"\x11MEMBER_ROLE_OWNER\x10\x01\x12\x15\n" +
	"\x11MEMBER_ROLE_ADMIN\x10\x02\x12\x19\n" +
	"\x15MEMBER_ROLE_RECRUITER\x10\x03\x12\x1e\n" +
	"\x1aMEMBER_ROLE_HIRING_MANAGER\x10\x04*\x7f\n" +
	"\fMemberStatus\x12\x1d\n" +
	"\x19MEMBER_STATUS_UNSPECIFIED\x10\x00\x12\x18\n" +
	"\x14MEMBER_STATUS_ACTIVE\x10\x01\x12\x1b\n" +
	"\x17MEMBER_STATUS_SUSPENDED\x10\x02\x12\x19\n" +
	"\x15MEMBER_STATUS_REMOVED\x10\x03*\xb2\x01\n" +
	"\x10InvitationStatus\x12!\n" +
	"\x1dINVITATION_STATUS_UNSPECIFIED\x10\x00\x12\x1d\n" +
	"\x19INVITATION_STATUS_PENDING\x10\x01\x12\x1e\n" +
	"\x1aINVITATION_STATUS_ACCEPTED\x10\x02\x12\x1d\n" +
	"\x19INVITATION_STATUS_REVOKED\x10\x03\x12\x1d\n" +
	"\x19INVITATION_STATUS_EXPIRED\x10\x04*\x9c\x02\n" +
	"\x19VerificationRequestStatus\x12+\n" +
	"'VERIFICATION_REQUEST_STATUS_UNSPECIFIED\x10\x00\x12'\n" +
	"#VERIFICATION_REQUEST_STATUS_PENDING\x10\x01\x12(\n" +
	"$VERIFICATION_REQUEST_STATUS_APPROVED\x10\x02\x12(\n" +
	"$VERIFICATION_REQUEST_STATUS_REJECTED\x10\x03\x12)\n" +
	"%VERIFICATION_REQUEST_STATUS_CANCELLED\x10\x04\x12*\n" +
	"&VERIFICATION_REQUEST_STATUS_SUPERSEDED\x10\x05*\x82\x01\n" +
	"\x14VerificationDecision\x12%\n" +
	"!VERIFICATION_DECISION_UNSPECIFIED\x10\x00\x12!\n" +
	"\x1dVERIFICATION_DECISION_APPROVE\x10\x01\x12 \n" +
	"\x1cVERIFICATION_DECISION_REJECT\x10\x02BJZHgithub.com/krackl1n/careeria/contracts/gen/careeria/company/v1;companyv1b\x06proto3"

var (
	file_careeria_company_v1_company_proto_rawDescOnce sync.Once
	file_careeria_company_v1_company_proto_rawDescData []byte
)

func file_careeria_company_v1_company_proto_rawDescGZIP() []byte {
	file_careeria_company_v1_company_proto_rawDescOnce.Do(func() {
		file_careeria_company_v1_company_proto_rawDescData = protoimpl.X.CompressGZIP(unsafe.Slice(unsafe.StringData(file_careeria_company_v1_company_proto_rawDesc), len(file_careeria_company_v1_company_proto_rawDesc)))
	})
	return file_careeria_company_v1_company_proto_rawDescData
}

var file_careeria_company_v1_company_proto_enumTypes = make([]protoimpl.EnumInfo, 7)
var file_careeria_company_v1_company_proto_msgTypes = make([]protoimpl.MessageInfo, 7)
var file_careeria_company_v1_company_proto_goTypes = []any{
	(CompanyLifecycle)(0),
	(VerificationState)(0),
	(MemberRole)(0),
	(MemberStatus)(0),
	(InvitationStatus)(0),
	(VerificationRequestStatus)(0),
	(VerificationDecision)(0),
	(*RegistrationDetails)(nil),
	(*CompanyDetails)(nil),
	(*CompanyBlock)(nil),
	(*Company)(nil),
	(*Member)(nil),
	(*Invitation)(nil),
	(*VerificationRequest)(nil),
	(*timestamppb.Timestamp)(nil),
}
var file_careeria_company_v1_company_proto_depIdxs = []int32{
	7,
	14,
	8,
	0,
	1,
	14,
	9,
	14,
	14,
	2,
	3,
	14,
	14,
	2,
	4,
	14,
	14,
	14,
	14,
	5,
	7,
	14,
	14,
	23,
	23,
	23,
	23,
	0,
}

func init() { file_careeria_company_v1_company_proto_init() }
func file_careeria_company_v1_company_proto_init() {
	if File_careeria_company_v1_company_proto != nil {
		return
	}
	type x struct{}
	out := protoimpl.TypeBuilder{
		File: protoimpl.DescBuilder{
			GoPackagePath: reflect.TypeOf(x{}).PkgPath(),
			RawDescriptor: unsafe.Slice(unsafe.StringData(file_careeria_company_v1_company_proto_rawDesc), len(file_careeria_company_v1_company_proto_rawDesc)),
			NumEnums:      7,
			NumMessages:   7,
			NumExtensions: 0,
			NumServices:   0,
		},
		GoTypes:           file_careeria_company_v1_company_proto_goTypes,
		DependencyIndexes: file_careeria_company_v1_company_proto_depIdxs,
		EnumInfos:         file_careeria_company_v1_company_proto_enumTypes,
		MessageInfos:      file_careeria_company_v1_company_proto_msgTypes,
	}.Build()
	File_careeria_company_v1_company_proto = out.File
	file_careeria_company_v1_company_proto_goTypes = nil
	file_careeria_company_v1_company_proto_depIdxs = nil
}
