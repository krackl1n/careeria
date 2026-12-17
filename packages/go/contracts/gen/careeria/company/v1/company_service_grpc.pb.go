// Code generated. DO NOT EDIT.

package companyv1

import (
	context "context"
	grpc "google.golang.org/grpc"
	codes "google.golang.org/grpc/codes"
	status "google.golang.org/grpc/status"
)

const _ = grpc.SupportPackageIsVersion9

const (
	CompanyService_CreateCompany_FullMethodName            = "/careeria.company.v1.CompanyService/CreateCompany"
	CompanyService_GetCompany_FullMethodName               = "/careeria.company.v1.CompanyService/GetCompany"
	CompanyService_UpdateCompany_FullMethodName            = "/careeria.company.v1.CompanyService/UpdateCompany"
	CompanyService_SubmitVerification_FullMethodName       = "/careeria.company.v1.CompanyService/SubmitVerification"
	CompanyService_DecideVerification_FullMethodName       = "/careeria.company.v1.CompanyService/DecideVerification"
	CompanyService_BlockCompany_FullMethodName             = "/careeria.company.v1.CompanyService/BlockCompany"
	CompanyService_UnblockCompany_FullMethodName           = "/careeria.company.v1.CompanyService/UnblockCompany"
	CompanyService_GetVerificationRequest_FullMethodName   = "/careeria.company.v1.CompanyService/GetVerificationRequest"
	CompanyService_ListVerificationRequests_FullMethodName = "/careeria.company.v1.CompanyService/ListVerificationRequests"
)

type CompanyServiceClient interface {
	CreateCompany(ctx context.Context, in *CreateCompanyRequest, opts ...grpc.CallOption) (*CreateCompanyResponse, error)
	GetCompany(ctx context.Context, in *GetCompanyRequest, opts ...grpc.CallOption) (*GetCompanyResponse, error)
	UpdateCompany(ctx context.Context, in *UpdateCompanyRequest, opts ...grpc.CallOption) (*UpdateCompanyResponse, error)
	SubmitVerification(ctx context.Context, in *SubmitVerificationRequest, opts ...grpc.CallOption) (*SubmitVerificationResponse, error)
	DecideVerification(ctx context.Context, in *DecideVerificationRequest, opts ...grpc.CallOption) (*DecideVerificationResponse, error)
	BlockCompany(ctx context.Context, in *BlockCompanyRequest, opts ...grpc.CallOption) (*BlockCompanyResponse, error)
	UnblockCompany(ctx context.Context, in *UnblockCompanyRequest, opts ...grpc.CallOption) (*UnblockCompanyResponse, error)
	GetVerificationRequest(ctx context.Context, in *GetVerificationRequestRequest, opts ...grpc.CallOption) (*GetVerificationRequestResponse, error)
	ListVerificationRequests(ctx context.Context, in *ListVerificationRequestsRequest, opts ...grpc.CallOption) (*ListVerificationRequestsResponse, error)
}

type companyServiceClient struct {
	cc grpc.ClientConnInterface
}

func NewCompanyServiceClient(cc grpc.ClientConnInterface) CompanyServiceClient {
	return &companyServiceClient{cc}
}

func (c *companyServiceClient) CreateCompany(ctx context.Context, in *CreateCompanyRequest, opts ...grpc.CallOption) (*CreateCompanyResponse, error) {
	cOpts := append([]grpc.CallOption{grpc.StaticMethod()}, opts...)
	out := new(CreateCompanyResponse)
	err := c.cc.Invoke(ctx, CompanyService_CreateCompany_FullMethodName, in, out, cOpts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (c *companyServiceClient) GetCompany(ctx context.Context, in *GetCompanyRequest, opts ...grpc.CallOption) (*GetCompanyResponse, error) {
	cOpts := append([]grpc.CallOption{grpc.StaticMethod()}, opts...)
	out := new(GetCompanyResponse)
	err := c.cc.Invoke(ctx, CompanyService_GetCompany_FullMethodName, in, out, cOpts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (c *companyServiceClient) UpdateCompany(ctx context.Context, in *UpdateCompanyRequest, opts ...grpc.CallOption) (*UpdateCompanyResponse, error) {
	cOpts := append([]grpc.CallOption{grpc.StaticMethod()}, opts...)
	out := new(UpdateCompanyResponse)
	err := c.cc.Invoke(ctx, CompanyService_UpdateCompany_FullMethodName, in, out, cOpts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (c *companyServiceClient) SubmitVerification(ctx context.Context, in *SubmitVerificationRequest, opts ...grpc.CallOption) (*SubmitVerificationResponse, error) {
	cOpts := append([]grpc.CallOption{grpc.StaticMethod()}, opts...)
	out := new(SubmitVerificationResponse)
	err := c.cc.Invoke(ctx, CompanyService_SubmitVerification_FullMethodName, in, out, cOpts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (c *companyServiceClient) DecideVerification(ctx context.Context, in *DecideVerificationRequest, opts ...grpc.CallOption) (*DecideVerificationResponse, error) {
	cOpts := append([]grpc.CallOption{grpc.StaticMethod()}, opts...)
	out := new(DecideVerificationResponse)
	err := c.cc.Invoke(ctx, CompanyService_DecideVerification_FullMethodName, in, out, cOpts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (c *companyServiceClient) BlockCompany(ctx context.Context, in *BlockCompanyRequest, opts ...grpc.CallOption) (*BlockCompanyResponse, error) {
	cOpts := append([]grpc.CallOption{grpc.StaticMethod()}, opts...)
	out := new(BlockCompanyResponse)
	err := c.cc.Invoke(ctx, CompanyService_BlockCompany_FullMethodName, in, out, cOpts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (c *companyServiceClient) UnblockCompany(ctx context.Context, in *UnblockCompanyRequest, opts ...grpc.CallOption) (*UnblockCompanyResponse, error) {
	cOpts := append([]grpc.CallOption{grpc.StaticMethod()}, opts...)
	out := new(UnblockCompanyResponse)
	err := c.cc.Invoke(ctx, CompanyService_UnblockCompany_FullMethodName, in, out, cOpts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (c *companyServiceClient) GetVerificationRequest(ctx context.Context, in *GetVerificationRequestRequest, opts ...grpc.CallOption) (*GetVerificationRequestResponse, error) {
	cOpts := append([]grpc.CallOption{grpc.StaticMethod()}, opts...)
	out := new(GetVerificationRequestResponse)
	err := c.cc.Invoke(ctx, CompanyService_GetVerificationRequest_FullMethodName, in, out, cOpts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (c *companyServiceClient) ListVerificationRequests(ctx context.Context, in *ListVerificationRequestsRequest, opts ...grpc.CallOption) (*ListVerificationRequestsResponse, error) {
	cOpts := append([]grpc.CallOption{grpc.StaticMethod()}, opts...)
	out := new(ListVerificationRequestsResponse)
	err := c.cc.Invoke(ctx, CompanyService_ListVerificationRequests_FullMethodName, in, out, cOpts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}

type CompanyServiceServer interface {
	CreateCompany(context.Context, *CreateCompanyRequest) (*CreateCompanyResponse, error)
	GetCompany(context.Context, *GetCompanyRequest) (*GetCompanyResponse, error)
	UpdateCompany(context.Context, *UpdateCompanyRequest) (*UpdateCompanyResponse, error)
	SubmitVerification(context.Context, *SubmitVerificationRequest) (*SubmitVerificationResponse, error)
	DecideVerification(context.Context, *DecideVerificationRequest) (*DecideVerificationResponse, error)
	BlockCompany(context.Context, *BlockCompanyRequest) (*BlockCompanyResponse, error)
	UnblockCompany(context.Context, *UnblockCompanyRequest) (*UnblockCompanyResponse, error)
	GetVerificationRequest(context.Context, *GetVerificationRequestRequest) (*GetVerificationRequestResponse, error)
	ListVerificationRequests(context.Context, *ListVerificationRequestsRequest) (*ListVerificationRequestsResponse, error)
	mustEmbedUnimplementedCompanyServiceServer()
}

type UnimplementedCompanyServiceServer struct{}

func (UnimplementedCompanyServiceServer) CreateCompany(context.Context, *CreateCompanyRequest) (*CreateCompanyResponse, error) {
	return nil, status.Errorf(codes.Unimplemented, "method CreateCompany not implemented")
}
func (UnimplementedCompanyServiceServer) GetCompany(context.Context, *GetCompanyRequest) (*GetCompanyResponse, error) {
	return nil, status.Errorf(codes.Unimplemented, "method GetCompany not implemented")
}
func (UnimplementedCompanyServiceServer) UpdateCompany(context.Context, *UpdateCompanyRequest) (*UpdateCompanyResponse, error) {
	return nil, status.Errorf(codes.Unimplemented, "method UpdateCompany not implemented")
}
func (UnimplementedCompanyServiceServer) SubmitVerification(context.Context, *SubmitVerificationRequest) (*SubmitVerificationResponse, error) {
	return nil, status.Errorf(codes.Unimplemented, "method SubmitVerification not implemented")
}
func (UnimplementedCompanyServiceServer) DecideVerification(context.Context, *DecideVerificationRequest) (*DecideVerificationResponse, error) {
	return nil, status.Errorf(codes.Unimplemented, "method DecideVerification not implemented")
}
func (UnimplementedCompanyServiceServer) BlockCompany(context.Context, *BlockCompanyRequest) (*BlockCompanyResponse, error) {
	return nil, status.Errorf(codes.Unimplemented, "method BlockCompany not implemented")
}
func (UnimplementedCompanyServiceServer) UnblockCompany(context.Context, *UnblockCompanyRequest) (*UnblockCompanyResponse, error) {
	return nil, status.Errorf(codes.Unimplemented, "method UnblockCompany not implemented")
}
func (UnimplementedCompanyServiceServer) GetVerificationRequest(context.Context, *GetVerificationRequestRequest) (*GetVerificationRequestResponse, error) {
	return nil, status.Errorf(codes.Unimplemented, "method GetVerificationRequest not implemented")
}
func (UnimplementedCompanyServiceServer) ListVerificationRequests(context.Context, *ListVerificationRequestsRequest) (*ListVerificationRequestsResponse, error) {
	return nil, status.Errorf(codes.Unimplemented, "method ListVerificationRequests not implemented")
}
func (UnimplementedCompanyServiceServer) mustEmbedUnimplementedCompanyServiceServer() {}
func (UnimplementedCompanyServiceServer) testEmbeddedByValue()                        {}

type UnsafeCompanyServiceServer interface {
	mustEmbedUnimplementedCompanyServiceServer()
}

func RegisterCompanyServiceServer(s grpc.ServiceRegistrar, srv CompanyServiceServer) {

	if t, ok := srv.(interface{ testEmbeddedByValue() }); ok {
		t.testEmbeddedByValue()
	}
	s.RegisterService(&CompanyService_ServiceDesc, srv)
}

func _CompanyService_CreateCompany_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(CreateCompanyRequest)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(CompanyServiceServer).CreateCompany(ctx, in)
	}
	info := &grpc.UnaryServerInfo{
		Server:     srv,
		FullMethod: CompanyService_CreateCompany_FullMethodName,
	}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(CompanyServiceServer).CreateCompany(ctx, req.(*CreateCompanyRequest))
	}
	return interceptor(ctx, in, info, handler)
}

func _CompanyService_GetCompany_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(GetCompanyRequest)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(CompanyServiceServer).GetCompany(ctx, in)
	}
	info := &grpc.UnaryServerInfo{
		Server:     srv,
		FullMethod: CompanyService_GetCompany_FullMethodName,
	}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(CompanyServiceServer).GetCompany(ctx, req.(*GetCompanyRequest))
	}
	return interceptor(ctx, in, info, handler)
}

func _CompanyService_UpdateCompany_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(UpdateCompanyRequest)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(CompanyServiceServer).UpdateCompany(ctx, in)
	}
	info := &grpc.UnaryServerInfo{
		Server:     srv,
		FullMethod: CompanyService_UpdateCompany_FullMethodName,
	}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(CompanyServiceServer).UpdateCompany(ctx, req.(*UpdateCompanyRequest))
	}
	return interceptor(ctx, in, info, handler)
}

func _CompanyService_SubmitVerification_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(SubmitVerificationRequest)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(CompanyServiceServer).SubmitVerification(ctx, in)
	}
	info := &grpc.UnaryServerInfo{
		Server:     srv,
		FullMethod: CompanyService_SubmitVerification_FullMethodName,
	}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(CompanyServiceServer).SubmitVerification(ctx, req.(*SubmitVerificationRequest))
	}
	return interceptor(ctx, in, info, handler)
}

func _CompanyService_DecideVerification_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(DecideVerificationRequest)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(CompanyServiceServer).DecideVerification(ctx, in)
	}
	info := &grpc.UnaryServerInfo{
		Server:     srv,
		FullMethod: CompanyService_DecideVerification_FullMethodName,
	}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(CompanyServiceServer).DecideVerification(ctx, req.(*DecideVerificationRequest))
	}
	return interceptor(ctx, in, info, handler)
}

func _CompanyService_BlockCompany_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(BlockCompanyRequest)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(CompanyServiceServer).BlockCompany(ctx, in)
	}
	info := &grpc.UnaryServerInfo{
		Server:     srv,
		FullMethod: CompanyService_BlockCompany_FullMethodName,
	}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(CompanyServiceServer).BlockCompany(ctx, req.(*BlockCompanyRequest))
	}
	return interceptor(ctx, in, info, handler)
}

func _CompanyService_UnblockCompany_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(UnblockCompanyRequest)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(CompanyServiceServer).UnblockCompany(ctx, in)
	}
	info := &grpc.UnaryServerInfo{
		Server:     srv,
		FullMethod: CompanyService_UnblockCompany_FullMethodName,
	}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(CompanyServiceServer).UnblockCompany(ctx, req.(*UnblockCompanyRequest))
	}
	return interceptor(ctx, in, info, handler)
}

func _CompanyService_GetVerificationRequest_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(GetVerificationRequestRequest)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(CompanyServiceServer).GetVerificationRequest(ctx, in)
	}
	info := &grpc.UnaryServerInfo{
		Server:     srv,
		FullMethod: CompanyService_GetVerificationRequest_FullMethodName,
	}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(CompanyServiceServer).GetVerificationRequest(ctx, req.(*GetVerificationRequestRequest))
	}
	return interceptor(ctx, in, info, handler)
}

func _CompanyService_ListVerificationRequests_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(ListVerificationRequestsRequest)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(CompanyServiceServer).ListVerificationRequests(ctx, in)
	}
	info := &grpc.UnaryServerInfo{
		Server:     srv,
		FullMethod: CompanyService_ListVerificationRequests_FullMethodName,
	}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(CompanyServiceServer).ListVerificationRequests(ctx, req.(*ListVerificationRequestsRequest))
	}
	return interceptor(ctx, in, info, handler)
}

var CompanyService_ServiceDesc = grpc.ServiceDesc{
	ServiceName: "careeria.company.v1.CompanyService",
	HandlerType: (*CompanyServiceServer)(nil),
	Methods: []grpc.MethodDesc{
		{
			MethodName: "CreateCompany",
			Handler:    _CompanyService_CreateCompany_Handler,
		},
		{
			MethodName: "GetCompany",
			Handler:    _CompanyService_GetCompany_Handler,
		},
		{
			MethodName: "UpdateCompany",
			Handler:    _CompanyService_UpdateCompany_Handler,
		},
		{
			MethodName: "SubmitVerification",
			Handler:    _CompanyService_SubmitVerification_Handler,
		},
		{
			MethodName: "DecideVerification",
			Handler:    _CompanyService_DecideVerification_Handler,
		},
		{
			MethodName: "BlockCompany",
			Handler:    _CompanyService_BlockCompany_Handler,
		},
		{
			MethodName: "UnblockCompany",
			Handler:    _CompanyService_UnblockCompany_Handler,
		},
		{
			MethodName: "GetVerificationRequest",
			Handler:    _CompanyService_GetVerificationRequest_Handler,
		},
		{
			MethodName: "ListVerificationRequests",
			Handler:    _CompanyService_ListVerificationRequests_Handler,
		},
	},
	Streams:  []grpc.StreamDesc{},
	Metadata: "careeria/company/v1/company_service.proto",
}
