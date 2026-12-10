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
	InterviewService_ScheduleInterview_FullMethodName           = "/careeria.hiring.v1.InterviewService/ScheduleInterview"
	InterviewService_CompleteInterview_FullMethodName           = "/careeria.hiring.v1.InterviewService/CompleteInterview"
	InterviewService_CancelInterview_FullMethodName             = "/careeria.hiring.v1.InterviewService/CancelInterview"
	InterviewService_SubmitFeedback_FullMethodName              = "/careeria.hiring.v1.InterviewService/SubmitFeedback"
	InterviewService_GetInterview_FullMethodName                = "/careeria.hiring.v1.InterviewService/GetInterview"
	InterviewService_ListInterviewsByApplication_FullMethodName = "/careeria.hiring.v1.InterviewService/ListInterviewsByApplication"
	InterviewService_GetMeetingAccess_FullMethodName            = "/careeria.hiring.v1.InterviewService/GetMeetingAccess"
)

type InterviewServiceClient interface {
	ScheduleInterview(ctx context.Context, in *ScheduleInterviewRequest, opts ...grpc.CallOption) (*ScheduleInterviewResponse, error)
	CompleteInterview(ctx context.Context, in *CompleteInterviewRequest, opts ...grpc.CallOption) (*CompleteInterviewResponse, error)
	CancelInterview(ctx context.Context, in *CancelInterviewRequest, opts ...grpc.CallOption) (*CancelInterviewResponse, error)
	SubmitFeedback(ctx context.Context, in *SubmitFeedbackRequest, opts ...grpc.CallOption) (*SubmitFeedbackResponse, error)
	GetInterview(ctx context.Context, in *GetInterviewRequest, opts ...grpc.CallOption) (*GetInterviewResponse, error)
	ListInterviewsByApplication(ctx context.Context, in *ListInterviewsByApplicationRequest, opts ...grpc.CallOption) (*ListInterviewsByApplicationResponse, error)
	GetMeetingAccess(ctx context.Context, in *GetMeetingAccessRequest, opts ...grpc.CallOption) (*GetMeetingAccessResponse, error)
}

type interviewServiceClient struct {
	cc grpc.ClientConnInterface
}

func NewInterviewServiceClient(cc grpc.ClientConnInterface) InterviewServiceClient {
	return &interviewServiceClient{cc}
}

func (c *interviewServiceClient) ScheduleInterview(ctx context.Context, in *ScheduleInterviewRequest, opts ...grpc.CallOption) (*ScheduleInterviewResponse, error) {
	cOpts := append([]grpc.CallOption{grpc.StaticMethod()}, opts...)
	out := new(ScheduleInterviewResponse)
	err := c.cc.Invoke(ctx, InterviewService_ScheduleInterview_FullMethodName, in, out, cOpts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (c *interviewServiceClient) CompleteInterview(ctx context.Context, in *CompleteInterviewRequest, opts ...grpc.CallOption) (*CompleteInterviewResponse, error) {
	cOpts := append([]grpc.CallOption{grpc.StaticMethod()}, opts...)
	out := new(CompleteInterviewResponse)
	err := c.cc.Invoke(ctx, InterviewService_CompleteInterview_FullMethodName, in, out, cOpts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (c *interviewServiceClient) CancelInterview(ctx context.Context, in *CancelInterviewRequest, opts ...grpc.CallOption) (*CancelInterviewResponse, error) {
	cOpts := append([]grpc.CallOption{grpc.StaticMethod()}, opts...)
	out := new(CancelInterviewResponse)
	err := c.cc.Invoke(ctx, InterviewService_CancelInterview_FullMethodName, in, out, cOpts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (c *interviewServiceClient) SubmitFeedback(ctx context.Context, in *SubmitFeedbackRequest, opts ...grpc.CallOption) (*SubmitFeedbackResponse, error) {
	cOpts := append([]grpc.CallOption{grpc.StaticMethod()}, opts...)
	out := new(SubmitFeedbackResponse)
	err := c.cc.Invoke(ctx, InterviewService_SubmitFeedback_FullMethodName, in, out, cOpts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (c *interviewServiceClient) GetInterview(ctx context.Context, in *GetInterviewRequest, opts ...grpc.CallOption) (*GetInterviewResponse, error) {
	cOpts := append([]grpc.CallOption{grpc.StaticMethod()}, opts...)
	out := new(GetInterviewResponse)
	err := c.cc.Invoke(ctx, InterviewService_GetInterview_FullMethodName, in, out, cOpts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (c *interviewServiceClient) ListInterviewsByApplication(ctx context.Context, in *ListInterviewsByApplicationRequest, opts ...grpc.CallOption) (*ListInterviewsByApplicationResponse, error) {
	cOpts := append([]grpc.CallOption{grpc.StaticMethod()}, opts...)
	out := new(ListInterviewsByApplicationResponse)
	err := c.cc.Invoke(ctx, InterviewService_ListInterviewsByApplication_FullMethodName, in, out, cOpts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (c *interviewServiceClient) GetMeetingAccess(ctx context.Context, in *GetMeetingAccessRequest, opts ...grpc.CallOption) (*GetMeetingAccessResponse, error) {
	cOpts := append([]grpc.CallOption{grpc.StaticMethod()}, opts...)
	out := new(GetMeetingAccessResponse)
	err := c.cc.Invoke(ctx, InterviewService_GetMeetingAccess_FullMethodName, in, out, cOpts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}

type InterviewServiceServer interface {
	ScheduleInterview(context.Context, *ScheduleInterviewRequest) (*ScheduleInterviewResponse, error)
	CompleteInterview(context.Context, *CompleteInterviewRequest) (*CompleteInterviewResponse, error)
	CancelInterview(context.Context, *CancelInterviewRequest) (*CancelInterviewResponse, error)
	SubmitFeedback(context.Context, *SubmitFeedbackRequest) (*SubmitFeedbackResponse, error)
	GetInterview(context.Context, *GetInterviewRequest) (*GetInterviewResponse, error)
	ListInterviewsByApplication(context.Context, *ListInterviewsByApplicationRequest) (*ListInterviewsByApplicationResponse, error)
	GetMeetingAccess(context.Context, *GetMeetingAccessRequest) (*GetMeetingAccessResponse, error)
	mustEmbedUnimplementedInterviewServiceServer()
}

type UnimplementedInterviewServiceServer struct{}

func (UnimplementedInterviewServiceServer) ScheduleInterview(context.Context, *ScheduleInterviewRequest) (*ScheduleInterviewResponse, error) {
	return nil, status.Errorf(codes.Unimplemented, "method ScheduleInterview not implemented")
}
func (UnimplementedInterviewServiceServer) CompleteInterview(context.Context, *CompleteInterviewRequest) (*CompleteInterviewResponse, error) {
	return nil, status.Errorf(codes.Unimplemented, "method CompleteInterview not implemented")
}
func (UnimplementedInterviewServiceServer) CancelInterview(context.Context, *CancelInterviewRequest) (*CancelInterviewResponse, error) {
	return nil, status.Errorf(codes.Unimplemented, "method CancelInterview not implemented")
}
func (UnimplementedInterviewServiceServer) SubmitFeedback(context.Context, *SubmitFeedbackRequest) (*SubmitFeedbackResponse, error) {
	return nil, status.Errorf(codes.Unimplemented, "method SubmitFeedback not implemented")
}
func (UnimplementedInterviewServiceServer) GetInterview(context.Context, *GetInterviewRequest) (*GetInterviewResponse, error) {
	return nil, status.Errorf(codes.Unimplemented, "method GetInterview not implemented")
}
func (UnimplementedInterviewServiceServer) ListInterviewsByApplication(context.Context, *ListInterviewsByApplicationRequest) (*ListInterviewsByApplicationResponse, error) {
	return nil, status.Errorf(codes.Unimplemented, "method ListInterviewsByApplication not implemented")
}
func (UnimplementedInterviewServiceServer) GetMeetingAccess(context.Context, *GetMeetingAccessRequest) (*GetMeetingAccessResponse, error) {
	return nil, status.Errorf(codes.Unimplemented, "method GetMeetingAccess not implemented")
}
func (UnimplementedInterviewServiceServer) mustEmbedUnimplementedInterviewServiceServer() {}
func (UnimplementedInterviewServiceServer) testEmbeddedByValue()                          {}

type UnsafeInterviewServiceServer interface {
	mustEmbedUnimplementedInterviewServiceServer()
}

func RegisterInterviewServiceServer(s grpc.ServiceRegistrar, srv InterviewServiceServer) {

	if t, ok := srv.(interface{ testEmbeddedByValue() }); ok {
		t.testEmbeddedByValue()
	}
	s.RegisterService(&InterviewService_ServiceDesc, srv)
}

func _InterviewService_ScheduleInterview_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(ScheduleInterviewRequest)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(InterviewServiceServer).ScheduleInterview(ctx, in)
	}
	info := &grpc.UnaryServerInfo{
		Server:     srv,
		FullMethod: InterviewService_ScheduleInterview_FullMethodName,
	}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(InterviewServiceServer).ScheduleInterview(ctx, req.(*ScheduleInterviewRequest))
	}
	return interceptor(ctx, in, info, handler)
}

func _InterviewService_CompleteInterview_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(CompleteInterviewRequest)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(InterviewServiceServer).CompleteInterview(ctx, in)
	}
	info := &grpc.UnaryServerInfo{
		Server:     srv,
		FullMethod: InterviewService_CompleteInterview_FullMethodName,
	}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(InterviewServiceServer).CompleteInterview(ctx, req.(*CompleteInterviewRequest))
	}
	return interceptor(ctx, in, info, handler)
}

func _InterviewService_CancelInterview_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(CancelInterviewRequest)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(InterviewServiceServer).CancelInterview(ctx, in)
	}
	info := &grpc.UnaryServerInfo{
		Server:     srv,
		FullMethod: InterviewService_CancelInterview_FullMethodName,
	}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(InterviewServiceServer).CancelInterview(ctx, req.(*CancelInterviewRequest))
	}
	return interceptor(ctx, in, info, handler)
}

func _InterviewService_SubmitFeedback_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(SubmitFeedbackRequest)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(InterviewServiceServer).SubmitFeedback(ctx, in)
	}
	info := &grpc.UnaryServerInfo{
		Server:     srv,
		FullMethod: InterviewService_SubmitFeedback_FullMethodName,
	}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(InterviewServiceServer).SubmitFeedback(ctx, req.(*SubmitFeedbackRequest))
	}
	return interceptor(ctx, in, info, handler)
}

func _InterviewService_GetInterview_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(GetInterviewRequest)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(InterviewServiceServer).GetInterview(ctx, in)
	}
	info := &grpc.UnaryServerInfo{
		Server:     srv,
		FullMethod: InterviewService_GetInterview_FullMethodName,
	}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(InterviewServiceServer).GetInterview(ctx, req.(*GetInterviewRequest))
	}
	return interceptor(ctx, in, info, handler)
}

func _InterviewService_ListInterviewsByApplication_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(ListInterviewsByApplicationRequest)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(InterviewServiceServer).ListInterviewsByApplication(ctx, in)
	}
	info := &grpc.UnaryServerInfo{
		Server:     srv,
		FullMethod: InterviewService_ListInterviewsByApplication_FullMethodName,
	}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(InterviewServiceServer).ListInterviewsByApplication(ctx, req.(*ListInterviewsByApplicationRequest))
	}
	return interceptor(ctx, in, info, handler)
}

func _InterviewService_GetMeetingAccess_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(GetMeetingAccessRequest)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(InterviewServiceServer).GetMeetingAccess(ctx, in)
	}
	info := &grpc.UnaryServerInfo{
		Server:     srv,
		FullMethod: InterviewService_GetMeetingAccess_FullMethodName,
	}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(InterviewServiceServer).GetMeetingAccess(ctx, req.(*GetMeetingAccessRequest))
	}
	return interceptor(ctx, in, info, handler)
}

var InterviewService_ServiceDesc = grpc.ServiceDesc{
	ServiceName: "careeria.hiring.v1.InterviewService",
	HandlerType: (*InterviewServiceServer)(nil),
	Methods: []grpc.MethodDesc{
		{
			MethodName: "ScheduleInterview",
			Handler:    _InterviewService_ScheduleInterview_Handler,
		},
		{
			MethodName: "CompleteInterview",
			Handler:    _InterviewService_CompleteInterview_Handler,
		},
		{
			MethodName: "CancelInterview",
			Handler:    _InterviewService_CancelInterview_Handler,
		},
		{
			MethodName: "SubmitFeedback",
			Handler:    _InterviewService_SubmitFeedback_Handler,
		},
		{
			MethodName: "GetInterview",
			Handler:    _InterviewService_GetInterview_Handler,
		},
		{
			MethodName: "ListInterviewsByApplication",
			Handler:    _InterviewService_ListInterviewsByApplication_Handler,
		},
		{
			MethodName: "GetMeetingAccess",
			Handler:    _InterviewService_GetMeetingAccess_Handler,
		},
	},
	Streams:  []grpc.StreamDesc{},
	Metadata: "careeria/hiring/v1/interview_service.proto",
}
