// Code generated. DO NOT EDIT.

package hiringv1

import (
	context "context"
	grpc "google.golang.org/grpc"
	codes "google.golang.org/grpc/codes"
	status "google.golang.org/grpc/status"
)

const _ = grpc.SupportPackageIsVersion9

const (
	ApplicationService_ApplyVacancy_FullMethodName        = "/careeria.hiring.v1.ApplicationService/ApplyVacancy"
	ApplicationService_ChangeStage_FullMethodName         = "/careeria.hiring.v1.ApplicationService/ChangeStage"
	ApplicationService_RejectApplication_FullMethodName   = "/careeria.hiring.v1.ApplicationService/RejectApplication"
	ApplicationService_WithdrawApplication_FullMethodName = "/careeria.hiring.v1.ApplicationService/WithdrawApplication"
	ApplicationService_GetApplication_FullMethodName      = "/careeria.hiring.v1.ApplicationService/GetApplication"
	ApplicationService_GetPipelineHistory_FullMethodName  = "/careeria.hiring.v1.ApplicationService/GetPipelineHistory"
)

type ApplicationServiceClient interface {
	ApplyVacancy(ctx context.Context, in *ApplyVacancyRequest, opts ...grpc.CallOption) (*ApplyVacancyResponse, error)
	ChangeStage(ctx context.Context, in *ChangeStageRequest, opts ...grpc.CallOption) (*ChangeStageResponse, error)
	RejectApplication(ctx context.Context, in *RejectApplicationRequest, opts ...grpc.CallOption) (*RejectApplicationResponse, error)
	WithdrawApplication(ctx context.Context, in *WithdrawApplicationRequest, opts ...grpc.CallOption) (*WithdrawApplicationResponse, error)
	GetApplication(ctx context.Context, in *GetApplicationRequest, opts ...grpc.CallOption) (*GetApplicationResponse, error)
	GetPipelineHistory(ctx context.Context, in *GetPipelineHistoryRequest, opts ...grpc.CallOption) (*GetPipelineHistoryResponse, error)
}

type applicationServiceClient struct {
	cc grpc.ClientConnInterface
}

func NewApplicationServiceClient(cc grpc.ClientConnInterface) ApplicationServiceClient {
	return &applicationServiceClient{cc}
}

func (c *applicationServiceClient) ApplyVacancy(ctx context.Context, in *ApplyVacancyRequest, opts ...grpc.CallOption) (*ApplyVacancyResponse, error) {
	cOpts := append([]grpc.CallOption{grpc.StaticMethod()}, opts...)
	out := new(ApplyVacancyResponse)
	err := c.cc.Invoke(ctx, ApplicationService_ApplyVacancy_FullMethodName, in, out, cOpts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (c *applicationServiceClient) ChangeStage(ctx context.Context, in *ChangeStageRequest, opts ...grpc.CallOption) (*ChangeStageResponse, error) {
	cOpts := append([]grpc.CallOption{grpc.StaticMethod()}, opts...)
	out := new(ChangeStageResponse)
	err := c.cc.Invoke(ctx, ApplicationService_ChangeStage_FullMethodName, in, out, cOpts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (c *applicationServiceClient) RejectApplication(ctx context.Context, in *RejectApplicationRequest, opts ...grpc.CallOption) (*RejectApplicationResponse, error) {
	cOpts := append([]grpc.CallOption{grpc.StaticMethod()}, opts...)
	out := new(RejectApplicationResponse)
	err := c.cc.Invoke(ctx, ApplicationService_RejectApplication_FullMethodName, in, out, cOpts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (c *applicationServiceClient) WithdrawApplication(ctx context.Context, in *WithdrawApplicationRequest, opts ...grpc.CallOption) (*WithdrawApplicationResponse, error) {
	cOpts := append([]grpc.CallOption{grpc.StaticMethod()}, opts...)
	out := new(WithdrawApplicationResponse)
	err := c.cc.Invoke(ctx, ApplicationService_WithdrawApplication_FullMethodName, in, out, cOpts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (c *applicationServiceClient) GetApplication(ctx context.Context, in *GetApplicationRequest, opts ...grpc.CallOption) (*GetApplicationResponse, error) {
	cOpts := append([]grpc.CallOption{grpc.StaticMethod()}, opts...)
	out := new(GetApplicationResponse)
	err := c.cc.Invoke(ctx, ApplicationService_GetApplication_FullMethodName, in, out, cOpts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (c *applicationServiceClient) GetPipelineHistory(ctx context.Context, in *GetPipelineHistoryRequest, opts ...grpc.CallOption) (*GetPipelineHistoryResponse, error) {
	cOpts := append([]grpc.CallOption{grpc.StaticMethod()}, opts...)
	out := new(GetPipelineHistoryResponse)
	err := c.cc.Invoke(ctx, ApplicationService_GetPipelineHistory_FullMethodName, in, out, cOpts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}

type ApplicationServiceServer interface {
	ApplyVacancy(context.Context, *ApplyVacancyRequest) (*ApplyVacancyResponse, error)
	ChangeStage(context.Context, *ChangeStageRequest) (*ChangeStageResponse, error)
	RejectApplication(context.Context, *RejectApplicationRequest) (*RejectApplicationResponse, error)
	WithdrawApplication(context.Context, *WithdrawApplicationRequest) (*WithdrawApplicationResponse, error)
	GetApplication(context.Context, *GetApplicationRequest) (*GetApplicationResponse, error)
	GetPipelineHistory(context.Context, *GetPipelineHistoryRequest) (*GetPipelineHistoryResponse, error)
	mustEmbedUnimplementedApplicationServiceServer()
}

type UnimplementedApplicationServiceServer struct{}

func (UnimplementedApplicationServiceServer) ApplyVacancy(context.Context, *ApplyVacancyRequest) (*ApplyVacancyResponse, error) {
	return nil, status.Errorf(codes.Unimplemented, "method ApplyVacancy not implemented")
}
func (UnimplementedApplicationServiceServer) ChangeStage(context.Context, *ChangeStageRequest) (*ChangeStageResponse, error) {
	return nil, status.Errorf(codes.Unimplemented, "method ChangeStage not implemented")
}
func (UnimplementedApplicationServiceServer) RejectApplication(context.Context, *RejectApplicationRequest) (*RejectApplicationResponse, error) {
	return nil, status.Errorf(codes.Unimplemented, "method RejectApplication not implemented")
}
func (UnimplementedApplicationServiceServer) WithdrawApplication(context.Context, *WithdrawApplicationRequest) (*WithdrawApplicationResponse, error) {
	return nil, status.Errorf(codes.Unimplemented, "method WithdrawApplication not implemented")
}
func (UnimplementedApplicationServiceServer) GetApplication(context.Context, *GetApplicationRequest) (*GetApplicationResponse, error) {
	return nil, status.Errorf(codes.Unimplemented, "method GetApplication not implemented")
}
func (UnimplementedApplicationServiceServer) GetPipelineHistory(context.Context, *GetPipelineHistoryRequest) (*GetPipelineHistoryResponse, error) {
	return nil, status.Errorf(codes.Unimplemented, "method GetPipelineHistory not implemented")
}
func (UnimplementedApplicationServiceServer) mustEmbedUnimplementedApplicationServiceServer() {}
func (UnimplementedApplicationServiceServer) testEmbeddedByValue()                            {}

type UnsafeApplicationServiceServer interface {
	mustEmbedUnimplementedApplicationServiceServer()
}

func RegisterApplicationServiceServer(s grpc.ServiceRegistrar, srv ApplicationServiceServer) {

	if t, ok := srv.(interface{ testEmbeddedByValue() }); ok {
		t.testEmbeddedByValue()
	}
	s.RegisterService(&ApplicationService_ServiceDesc, srv)
}

func _ApplicationService_ApplyVacancy_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(ApplyVacancyRequest)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(ApplicationServiceServer).ApplyVacancy(ctx, in)
	}
	info := &grpc.UnaryServerInfo{
		Server:     srv,
		FullMethod: ApplicationService_ApplyVacancy_FullMethodName,
	}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(ApplicationServiceServer).ApplyVacancy(ctx, req.(*ApplyVacancyRequest))
	}
	return interceptor(ctx, in, info, handler)
}

func _ApplicationService_ChangeStage_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(ChangeStageRequest)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(ApplicationServiceServer).ChangeStage(ctx, in)
	}
	info := &grpc.UnaryServerInfo{
		Server:     srv,
		FullMethod: ApplicationService_ChangeStage_FullMethodName,
	}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(ApplicationServiceServer).ChangeStage(ctx, req.(*ChangeStageRequest))
	}
	return interceptor(ctx, in, info, handler)
}

func _ApplicationService_RejectApplication_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(RejectApplicationRequest)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(ApplicationServiceServer).RejectApplication(ctx, in)
	}
	info := &grpc.UnaryServerInfo{
		Server:     srv,
		FullMethod: ApplicationService_RejectApplication_FullMethodName,
	}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(ApplicationServiceServer).RejectApplication(ctx, req.(*RejectApplicationRequest))
	}
	return interceptor(ctx, in, info, handler)
}

func _ApplicationService_WithdrawApplication_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(WithdrawApplicationRequest)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(ApplicationServiceServer).WithdrawApplication(ctx, in)
	}
	info := &grpc.UnaryServerInfo{
		Server:     srv,
		FullMethod: ApplicationService_WithdrawApplication_FullMethodName,
	}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(ApplicationServiceServer).WithdrawApplication(ctx, req.(*WithdrawApplicationRequest))
	}
	return interceptor(ctx, in, info, handler)
}

func _ApplicationService_GetApplication_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(GetApplicationRequest)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(ApplicationServiceServer).GetApplication(ctx, in)
	}
	info := &grpc.UnaryServerInfo{
		Server:     srv,
		FullMethod: ApplicationService_GetApplication_FullMethodName,
	}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(ApplicationServiceServer).GetApplication(ctx, req.(*GetApplicationRequest))
	}
	return interceptor(ctx, in, info, handler)
}

func _ApplicationService_GetPipelineHistory_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(GetPipelineHistoryRequest)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(ApplicationServiceServer).GetPipelineHistory(ctx, in)
	}
	info := &grpc.UnaryServerInfo{
		Server:     srv,
		FullMethod: ApplicationService_GetPipelineHistory_FullMethodName,
	}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(ApplicationServiceServer).GetPipelineHistory(ctx, req.(*GetPipelineHistoryRequest))
	}
	return interceptor(ctx, in, info, handler)
}

var ApplicationService_ServiceDesc = grpc.ServiceDesc{
	ServiceName: "careeria.hiring.v1.ApplicationService",
	HandlerType: (*ApplicationServiceServer)(nil),
	Methods: []grpc.MethodDesc{
		{
			MethodName: "ApplyVacancy",
			Handler:    _ApplicationService_ApplyVacancy_Handler,
		},
		{
			MethodName: "ChangeStage",
			Handler:    _ApplicationService_ChangeStage_Handler,
		},
		{
			MethodName: "RejectApplication",
			Handler:    _ApplicationService_RejectApplication_Handler,
		},
		{
			MethodName: "WithdrawApplication",
			Handler:    _ApplicationService_WithdrawApplication_Handler,
		},
		{
			MethodName: "GetApplication",
			Handler:    _ApplicationService_GetApplication_Handler,
		},
		{
			MethodName: "GetPipelineHistory",
			Handler:    _ApplicationService_GetPipelineHistory_Handler,
		},
	},
	Streams:  []grpc.StreamDesc{},
	Metadata: "careeria/hiring/v1/application_service.proto",
}
