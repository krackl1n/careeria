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
	OfferService_CreateOffer_FullMethodName           = "/careeria.hiring.v1.OfferService/CreateOffer"
	OfferService_SendOffer_FullMethodName             = "/careeria.hiring.v1.OfferService/SendOffer"
	OfferService_AcceptOffer_FullMethodName           = "/careeria.hiring.v1.OfferService/AcceptOffer"
	OfferService_DeclineOffer_FullMethodName          = "/careeria.hiring.v1.OfferService/DeclineOffer"
	OfferService_RevokeOffer_FullMethodName           = "/careeria.hiring.v1.OfferService/RevokeOffer"
	OfferService_GetOffer_FullMethodName              = "/careeria.hiring.v1.OfferService/GetOffer"
	OfferService_GetOfferByApplication_FullMethodName = "/careeria.hiring.v1.OfferService/GetOfferByApplication"
)

type OfferServiceClient interface {
	CreateOffer(ctx context.Context, in *CreateOfferRequest, opts ...grpc.CallOption) (*CreateOfferResponse, error)
	SendOffer(ctx context.Context, in *SendOfferRequest, opts ...grpc.CallOption) (*SendOfferResponse, error)
	AcceptOffer(ctx context.Context, in *AcceptOfferRequest, opts ...grpc.CallOption) (*AcceptOfferResponse, error)
	DeclineOffer(ctx context.Context, in *DeclineOfferRequest, opts ...grpc.CallOption) (*DeclineOfferResponse, error)
	RevokeOffer(ctx context.Context, in *RevokeOfferRequest, opts ...grpc.CallOption) (*RevokeOfferResponse, error)
	GetOffer(ctx context.Context, in *GetOfferRequest, opts ...grpc.CallOption) (*GetOfferResponse, error)
	GetOfferByApplication(ctx context.Context, in *GetOfferByApplicationRequest, opts ...grpc.CallOption) (*GetOfferByApplicationResponse, error)
}

type offerServiceClient struct {
	cc grpc.ClientConnInterface
}

func NewOfferServiceClient(cc grpc.ClientConnInterface) OfferServiceClient {
	return &offerServiceClient{cc}
}

func (c *offerServiceClient) CreateOffer(ctx context.Context, in *CreateOfferRequest, opts ...grpc.CallOption) (*CreateOfferResponse, error) {
	cOpts := append([]grpc.CallOption{grpc.StaticMethod()}, opts...)
	out := new(CreateOfferResponse)
	err := c.cc.Invoke(ctx, OfferService_CreateOffer_FullMethodName, in, out, cOpts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (c *offerServiceClient) SendOffer(ctx context.Context, in *SendOfferRequest, opts ...grpc.CallOption) (*SendOfferResponse, error) {
	cOpts := append([]grpc.CallOption{grpc.StaticMethod()}, opts...)
	out := new(SendOfferResponse)
	err := c.cc.Invoke(ctx, OfferService_SendOffer_FullMethodName, in, out, cOpts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (c *offerServiceClient) AcceptOffer(ctx context.Context, in *AcceptOfferRequest, opts ...grpc.CallOption) (*AcceptOfferResponse, error) {
	cOpts := append([]grpc.CallOption{grpc.StaticMethod()}, opts...)
	out := new(AcceptOfferResponse)
	err := c.cc.Invoke(ctx, OfferService_AcceptOffer_FullMethodName, in, out, cOpts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (c *offerServiceClient) DeclineOffer(ctx context.Context, in *DeclineOfferRequest, opts ...grpc.CallOption) (*DeclineOfferResponse, error) {
	cOpts := append([]grpc.CallOption{grpc.StaticMethod()}, opts...)
	out := new(DeclineOfferResponse)
	err := c.cc.Invoke(ctx, OfferService_DeclineOffer_FullMethodName, in, out, cOpts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (c *offerServiceClient) RevokeOffer(ctx context.Context, in *RevokeOfferRequest, opts ...grpc.CallOption) (*RevokeOfferResponse, error) {
	cOpts := append([]grpc.CallOption{grpc.StaticMethod()}, opts...)
	out := new(RevokeOfferResponse)
	err := c.cc.Invoke(ctx, OfferService_RevokeOffer_FullMethodName, in, out, cOpts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (c *offerServiceClient) GetOffer(ctx context.Context, in *GetOfferRequest, opts ...grpc.CallOption) (*GetOfferResponse, error) {
	cOpts := append([]grpc.CallOption{grpc.StaticMethod()}, opts...)
	out := new(GetOfferResponse)
	err := c.cc.Invoke(ctx, OfferService_GetOffer_FullMethodName, in, out, cOpts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (c *offerServiceClient) GetOfferByApplication(ctx context.Context, in *GetOfferByApplicationRequest, opts ...grpc.CallOption) (*GetOfferByApplicationResponse, error) {
	cOpts := append([]grpc.CallOption{grpc.StaticMethod()}, opts...)
	out := new(GetOfferByApplicationResponse)
	err := c.cc.Invoke(ctx, OfferService_GetOfferByApplication_FullMethodName, in, out, cOpts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}

type OfferServiceServer interface {
	CreateOffer(context.Context, *CreateOfferRequest) (*CreateOfferResponse, error)
	SendOffer(context.Context, *SendOfferRequest) (*SendOfferResponse, error)
	AcceptOffer(context.Context, *AcceptOfferRequest) (*AcceptOfferResponse, error)
	DeclineOffer(context.Context, *DeclineOfferRequest) (*DeclineOfferResponse, error)
	RevokeOffer(context.Context, *RevokeOfferRequest) (*RevokeOfferResponse, error)
	GetOffer(context.Context, *GetOfferRequest) (*GetOfferResponse, error)
	GetOfferByApplication(context.Context, *GetOfferByApplicationRequest) (*GetOfferByApplicationResponse, error)
	mustEmbedUnimplementedOfferServiceServer()
}

type UnimplementedOfferServiceServer struct{}

func (UnimplementedOfferServiceServer) CreateOffer(context.Context, *CreateOfferRequest) (*CreateOfferResponse, error) {
	return nil, status.Errorf(codes.Unimplemented, "method CreateOffer not implemented")
}
func (UnimplementedOfferServiceServer) SendOffer(context.Context, *SendOfferRequest) (*SendOfferResponse, error) {
	return nil, status.Errorf(codes.Unimplemented, "method SendOffer not implemented")
}
func (UnimplementedOfferServiceServer) AcceptOffer(context.Context, *AcceptOfferRequest) (*AcceptOfferResponse, error) {
	return nil, status.Errorf(codes.Unimplemented, "method AcceptOffer not implemented")
}
func (UnimplementedOfferServiceServer) DeclineOffer(context.Context, *DeclineOfferRequest) (*DeclineOfferResponse, error) {
	return nil, status.Errorf(codes.Unimplemented, "method DeclineOffer not implemented")
}
func (UnimplementedOfferServiceServer) RevokeOffer(context.Context, *RevokeOfferRequest) (*RevokeOfferResponse, error) {
	return nil, status.Errorf(codes.Unimplemented, "method RevokeOffer not implemented")
}
func (UnimplementedOfferServiceServer) GetOffer(context.Context, *GetOfferRequest) (*GetOfferResponse, error) {
	return nil, status.Errorf(codes.Unimplemented, "method GetOffer not implemented")
}
func (UnimplementedOfferServiceServer) GetOfferByApplication(context.Context, *GetOfferByApplicationRequest) (*GetOfferByApplicationResponse, error) {
	return nil, status.Errorf(codes.Unimplemented, "method GetOfferByApplication not implemented")
}
func (UnimplementedOfferServiceServer) mustEmbedUnimplementedOfferServiceServer() {}
func (UnimplementedOfferServiceServer) testEmbeddedByValue()                      {}

type UnsafeOfferServiceServer interface {
	mustEmbedUnimplementedOfferServiceServer()
}

func RegisterOfferServiceServer(s grpc.ServiceRegistrar, srv OfferServiceServer) {

	if t, ok := srv.(interface{ testEmbeddedByValue() }); ok {
		t.testEmbeddedByValue()
	}
	s.RegisterService(&OfferService_ServiceDesc, srv)
}

func _OfferService_CreateOffer_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(CreateOfferRequest)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(OfferServiceServer).CreateOffer(ctx, in)
	}
	info := &grpc.UnaryServerInfo{
		Server:     srv,
		FullMethod: OfferService_CreateOffer_FullMethodName,
	}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(OfferServiceServer).CreateOffer(ctx, req.(*CreateOfferRequest))
	}
	return interceptor(ctx, in, info, handler)
}

func _OfferService_SendOffer_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(SendOfferRequest)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(OfferServiceServer).SendOffer(ctx, in)
	}
	info := &grpc.UnaryServerInfo{
		Server:     srv,
		FullMethod: OfferService_SendOffer_FullMethodName,
	}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(OfferServiceServer).SendOffer(ctx, req.(*SendOfferRequest))
	}
	return interceptor(ctx, in, info, handler)
}

func _OfferService_AcceptOffer_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(AcceptOfferRequest)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(OfferServiceServer).AcceptOffer(ctx, in)
	}
	info := &grpc.UnaryServerInfo{
		Server:     srv,
		FullMethod: OfferService_AcceptOffer_FullMethodName,
	}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(OfferServiceServer).AcceptOffer(ctx, req.(*AcceptOfferRequest))
	}
	return interceptor(ctx, in, info, handler)
}

func _OfferService_DeclineOffer_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(DeclineOfferRequest)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(OfferServiceServer).DeclineOffer(ctx, in)
	}
	info := &grpc.UnaryServerInfo{
		Server:     srv,
		FullMethod: OfferService_DeclineOffer_FullMethodName,
	}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(OfferServiceServer).DeclineOffer(ctx, req.(*DeclineOfferRequest))
	}
	return interceptor(ctx, in, info, handler)
}

func _OfferService_RevokeOffer_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(RevokeOfferRequest)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(OfferServiceServer).RevokeOffer(ctx, in)
	}
	info := &grpc.UnaryServerInfo{
		Server:     srv,
		FullMethod: OfferService_RevokeOffer_FullMethodName,
	}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(OfferServiceServer).RevokeOffer(ctx, req.(*RevokeOfferRequest))
	}
	return interceptor(ctx, in, info, handler)
}

func _OfferService_GetOffer_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(GetOfferRequest)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(OfferServiceServer).GetOffer(ctx, in)
	}
	info := &grpc.UnaryServerInfo{
		Server:     srv,
		FullMethod: OfferService_GetOffer_FullMethodName,
	}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(OfferServiceServer).GetOffer(ctx, req.(*GetOfferRequest))
	}
	return interceptor(ctx, in, info, handler)
}

func _OfferService_GetOfferByApplication_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(GetOfferByApplicationRequest)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(OfferServiceServer).GetOfferByApplication(ctx, in)
	}
	info := &grpc.UnaryServerInfo{
		Server:     srv,
		FullMethod: OfferService_GetOfferByApplication_FullMethodName,
	}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(OfferServiceServer).GetOfferByApplication(ctx, req.(*GetOfferByApplicationRequest))
	}
	return interceptor(ctx, in, info, handler)
}

var OfferService_ServiceDesc = grpc.ServiceDesc{
	ServiceName: "careeria.hiring.v1.OfferService",
	HandlerType: (*OfferServiceServer)(nil),
	Methods: []grpc.MethodDesc{
		{
			MethodName: "CreateOffer",
			Handler:    _OfferService_CreateOffer_Handler,
		},
		{
			MethodName: "SendOffer",
			Handler:    _OfferService_SendOffer_Handler,
		},
		{
			MethodName: "AcceptOffer",
			Handler:    _OfferService_AcceptOffer_Handler,
		},
		{
			MethodName: "DeclineOffer",
			Handler:    _OfferService_DeclineOffer_Handler,
		},
		{
			MethodName: "RevokeOffer",
			Handler:    _OfferService_RevokeOffer_Handler,
		},
		{
			MethodName: "GetOffer",
			Handler:    _OfferService_GetOffer_Handler,
		},
		{
			MethodName: "GetOfferByApplication",
			Handler:    _OfferService_GetOfferByApplication_Handler,
		},
	},
	Streams:  []grpc.StreamDesc{},
	Metadata: "careeria/hiring/v1/offer_service.proto",
}
