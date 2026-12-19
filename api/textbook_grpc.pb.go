package api

import (
	context "context"
	grpc "google.golang.org/grpc"
	codes "google.golang.org/grpc/codes"
	status "google.golang.org/grpc/status"
)

const _ = grpc.SupportPackageIsVersion9

const (
	Documents_UploadDocument_FullMethodName    = "/textbook.v1.Documents/UploadDocument"
	Documents_GetDocumentStatus_FullMethodName = "/textbook.v1.Documents/GetDocumentStatus"
	Documents_GetDocumentFile_FullMethodName   = "/textbook.v1.Documents/GetDocumentFile"
	Documents_GetDocumentText_FullMethodName   = "/textbook.v1.Documents/GetDocumentText"
)

type DocumentsClient interface {
	UploadDocument(ctx context.Context, in *Upload, opts ...grpc.CallOption) (*DocumentID, error)
	GetDocumentStatus(ctx context.Context, in *DocumentID, opts ...grpc.CallOption) (*DocumentStatus, error)
	GetDocumentFile(ctx context.Context, in *DocumentID, opts ...grpc.CallOption) (*PdfFile, error)
	GetDocumentText(ctx context.Context, in *PageRange, opts ...grpc.CallOption) (*PageList, error)
}

type documentsClient struct {
	cc grpc.ClientConnInterface
}

func NewDocumentsClient(cc grpc.ClientConnInterface) DocumentsClient {
	return &documentsClient{cc}
}

func (c *documentsClient) UploadDocument(ctx context.Context, in *Upload, opts ...grpc.CallOption) (*DocumentID, error) {
	cOpts := append([]grpc.CallOption{grpc.StaticMethod()}, opts...)
	out := new(DocumentID)
	err := c.cc.Invoke(ctx, Documents_UploadDocument_FullMethodName, in, out, cOpts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (c *documentsClient) GetDocumentStatus(ctx context.Context, in *DocumentID, opts ...grpc.CallOption) (*DocumentStatus, error) {
	cOpts := append([]grpc.CallOption{grpc.StaticMethod()}, opts...)
	out := new(DocumentStatus)
	err := c.cc.Invoke(ctx, Documents_GetDocumentStatus_FullMethodName, in, out, cOpts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (c *documentsClient) GetDocumentFile(ctx context.Context, in *DocumentID, opts ...grpc.CallOption) (*PdfFile, error) {
	cOpts := append([]grpc.CallOption{grpc.StaticMethod()}, opts...)
	out := new(PdfFile)
	err := c.cc.Invoke(ctx, Documents_GetDocumentFile_FullMethodName, in, out, cOpts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (c *documentsClient) GetDocumentText(ctx context.Context, in *PageRange, opts ...grpc.CallOption) (*PageList, error) {
	cOpts := append([]grpc.CallOption{grpc.StaticMethod()}, opts...)
	out := new(PageList)
	err := c.cc.Invoke(ctx, Documents_GetDocumentText_FullMethodName, in, out, cOpts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}

type DocumentsServer interface {
	UploadDocument(context.Context, *Upload) (*DocumentID, error)
	GetDocumentStatus(context.Context, *DocumentID) (*DocumentStatus, error)
	GetDocumentFile(context.Context, *DocumentID) (*PdfFile, error)
	GetDocumentText(context.Context, *PageRange) (*PageList, error)
	mustEmbedUnimplementedDocumentsServer()
}

type UnimplementedDocumentsServer struct{}

func (UnimplementedDocumentsServer) UploadDocument(context.Context, *Upload) (*DocumentID, error) {
	return nil, status.Errorf(codes.Unimplemented, "method UploadDocument not implemented")
}
func (UnimplementedDocumentsServer) GetDocumentStatus(context.Context, *DocumentID) (*DocumentStatus, error) {
	return nil, status.Errorf(codes.Unimplemented, "method GetDocumentStatus not implemented")
}
func (UnimplementedDocumentsServer) GetDocumentFile(context.Context, *DocumentID) (*PdfFile, error) {
	return nil, status.Errorf(codes.Unimplemented, "method GetDocumentFile not implemented")
}
func (UnimplementedDocumentsServer) GetDocumentText(context.Context, *PageRange) (*PageList, error) {
	return nil, status.Errorf(codes.Unimplemented, "method GetDocumentText not implemented")
}
func (UnimplementedDocumentsServer) mustEmbedUnimplementedDocumentsServer() {}
func (UnimplementedDocumentsServer) testEmbeddedByValue()                   {}

type UnsafeDocumentsServer interface {
	mustEmbedUnimplementedDocumentsServer()
}

func RegisterDocumentsServer(s grpc.ServiceRegistrar, srv DocumentsServer) {

	if t, ok := srv.(interface{ testEmbeddedByValue() }); ok {
		t.testEmbeddedByValue()
	}
	s.RegisterService(&Documents_ServiceDesc, srv)
}

func _Documents_UploadDocument_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(Upload)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(DocumentsServer).UploadDocument(ctx, in)
	}
	info := &grpc.UnaryServerInfo{
		Server:     srv,
		FullMethod: Documents_UploadDocument_FullMethodName,
	}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(DocumentsServer).UploadDocument(ctx, req.(*Upload))
	}
	return interceptor(ctx, in, info, handler)
}

func _Documents_GetDocumentStatus_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(DocumentID)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(DocumentsServer).GetDocumentStatus(ctx, in)
	}
	info := &grpc.UnaryServerInfo{
		Server:     srv,
		FullMethod: Documents_GetDocumentStatus_FullMethodName,
	}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(DocumentsServer).GetDocumentStatus(ctx, req.(*DocumentID))
	}
	return interceptor(ctx, in, info, handler)
}

func _Documents_GetDocumentFile_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(DocumentID)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(DocumentsServer).GetDocumentFile(ctx, in)
	}
	info := &grpc.UnaryServerInfo{
		Server:     srv,
		FullMethod: Documents_GetDocumentFile_FullMethodName,
	}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(DocumentsServer).GetDocumentFile(ctx, req.(*DocumentID))
	}
	return interceptor(ctx, in, info, handler)
}

func _Documents_GetDocumentText_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(PageRange)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(DocumentsServer).GetDocumentText(ctx, in)
	}
	info := &grpc.UnaryServerInfo{
		Server:     srv,
		FullMethod: Documents_GetDocumentText_FullMethodName,
	}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(DocumentsServer).GetDocumentText(ctx, req.(*PageRange))
	}
	return interceptor(ctx, in, info, handler)
}

var Documents_ServiceDesc = grpc.ServiceDesc{
	ServiceName: "textbook.v1.Documents",
	HandlerType: (*DocumentsServer)(nil),
	Methods: []grpc.MethodDesc{
		{
			MethodName: "UploadDocument",
			Handler:    _Documents_UploadDocument_Handler,
		},
		{
			MethodName: "GetDocumentStatus",
			Handler:    _Documents_GetDocumentStatus_Handler,
		},
		{
			MethodName: "GetDocumentFile",
			Handler:    _Documents_GetDocumentFile_Handler,
		},
		{
			MethodName: "GetDocumentText",
			Handler:    _Documents_GetDocumentText_Handler,
		},
	},
	Streams:  []grpc.StreamDesc{},
	Metadata: "api/textbook.proto",
}

const (
	Cleaning_GetPages_FullMethodName = "/textbook.v1.Cleaning/GetPages"
)

type CleaningClient interface {
	GetPages(ctx context.Context, in *PageRange, opts ...grpc.CallOption) (*PageList, error)
}

type cleaningClient struct {
	cc grpc.ClientConnInterface
}

func NewCleaningClient(cc grpc.ClientConnInterface) CleaningClient {
	return &cleaningClient{cc}
}

func (c *cleaningClient) GetPages(ctx context.Context, in *PageRange, opts ...grpc.CallOption) (*PageList, error) {
	cOpts := append([]grpc.CallOption{grpc.StaticMethod()}, opts...)
	out := new(PageList)
	err := c.cc.Invoke(ctx, Cleaning_GetPages_FullMethodName, in, out, cOpts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}

type CleaningServer interface {
	GetPages(context.Context, *PageRange) (*PageList, error)
	mustEmbedUnimplementedCleaningServer()
}

type UnimplementedCleaningServer struct{}

func (UnimplementedCleaningServer) GetPages(context.Context, *PageRange) (*PageList, error) {
	return nil, status.Errorf(codes.Unimplemented, "method GetPages not implemented")
}
func (UnimplementedCleaningServer) mustEmbedUnimplementedCleaningServer() {}
func (UnimplementedCleaningServer) testEmbeddedByValue()                  {}

type UnsafeCleaningServer interface {
	mustEmbedUnimplementedCleaningServer()
}

func RegisterCleaningServer(s grpc.ServiceRegistrar, srv CleaningServer) {

	if t, ok := srv.(interface{ testEmbeddedByValue() }); ok {
		t.testEmbeddedByValue()
	}
	s.RegisterService(&Cleaning_ServiceDesc, srv)
}

func _Cleaning_GetPages_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(PageRange)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(CleaningServer).GetPages(ctx, in)
	}
	info := &grpc.UnaryServerInfo{
		Server:     srv,
		FullMethod: Cleaning_GetPages_FullMethodName,
	}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(CleaningServer).GetPages(ctx, req.(*PageRange))
	}
	return interceptor(ctx, in, info, handler)
}

var Cleaning_ServiceDesc = grpc.ServiceDesc{
	ServiceName: "textbook.v1.Cleaning",
	HandlerType: (*CleaningServer)(nil),
	Methods: []grpc.MethodDesc{
		{
			MethodName: "GetPages",
			Handler:    _Cleaning_GetPages_Handler,
		},
	},
	Streams:  []grpc.StreamDesc{},
	Metadata: "api/textbook.proto",
}
