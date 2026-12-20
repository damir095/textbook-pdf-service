package api

import (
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

type Upload struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	Pdf           []byte                 `protobuf:"bytes,1,opt,name=pdf,proto3" json:"pdf,omitempty"`
	ForceOcr      bool                   `protobuf:"varint,2,opt,name=force_ocr,json=forceOcr,proto3" json:"force_ocr,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *Upload) Reset() {
	*x = Upload{}
	mi := &file_api_textbook_proto_msgTypes[0]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *Upload) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*Upload) ProtoMessage() {}

func (x *Upload) ProtoReflect() protoreflect.Message {
	mi := &file_api_textbook_proto_msgTypes[0]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*Upload) Descriptor() ([]byte, []int) {
	return file_api_textbook_proto_rawDescGZIP(), []int{0}
}

func (x *Upload) GetPdf() []byte {
	if x != nil {
		return x.Pdf
	}
	return nil
}

func (x *Upload) GetForceOcr() bool {
	if x != nil {
		return x.ForceOcr
	}
	return false
}

type DocumentID struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	Id            string                 `protobuf:"bytes,1,opt,name=id,proto3" json:"id,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *DocumentID) Reset() {
	*x = DocumentID{}
	mi := &file_api_textbook_proto_msgTypes[1]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *DocumentID) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*DocumentID) ProtoMessage() {}

func (x *DocumentID) ProtoReflect() protoreflect.Message {
	mi := &file_api_textbook_proto_msgTypes[1]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*DocumentID) Descriptor() ([]byte, []int) {
	return file_api_textbook_proto_rawDescGZIP(), []int{1}
}

func (x *DocumentID) GetId() string {
	if x != nil {
		return x.Id
	}
	return ""
}

type DocumentStatus struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	Status        string                 `protobuf:"bytes,1,opt,name=status,proto3" json:"status,omitempty"`
	PagesReady    int32                  `protobuf:"varint,2,opt,name=pages_ready,json=pagesReady,proto3" json:"pages_ready,omitempty"`
	PagesTotal    int32                  `protobuf:"varint,3,opt,name=pages_total,json=pagesTotal,proto3" json:"pages_total,omitempty"`
	Error         string                 `protobuf:"bytes,4,opt,name=error,proto3" json:"error,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *DocumentStatus) Reset() {
	*x = DocumentStatus{}
	mi := &file_api_textbook_proto_msgTypes[2]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *DocumentStatus) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*DocumentStatus) ProtoMessage() {}

func (x *DocumentStatus) ProtoReflect() protoreflect.Message {
	mi := &file_api_textbook_proto_msgTypes[2]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*DocumentStatus) Descriptor() ([]byte, []int) {
	return file_api_textbook_proto_rawDescGZIP(), []int{2}
}

func (x *DocumentStatus) GetStatus() string {
	if x != nil {
		return x.Status
	}
	return ""
}

func (x *DocumentStatus) GetPagesReady() int32 {
	if x != nil {
		return x.PagesReady
	}
	return 0
}

func (x *DocumentStatus) GetPagesTotal() int32 {
	if x != nil {
		return x.PagesTotal
	}
	return 0
}

func (x *DocumentStatus) GetError() string {
	if x != nil {
		return x.Error
	}
	return ""
}

type PdfFile struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	Pdf           []byte                 `protobuf:"bytes,1,opt,name=pdf,proto3" json:"pdf,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *PdfFile) Reset() {
	*x = PdfFile{}
	mi := &file_api_textbook_proto_msgTypes[3]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *PdfFile) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*PdfFile) ProtoMessage() {}

func (x *PdfFile) ProtoReflect() protoreflect.Message {
	mi := &file_api_textbook_proto_msgTypes[3]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*PdfFile) Descriptor() ([]byte, []int) {
	return file_api_textbook_proto_rawDescGZIP(), []int{3}
}

func (x *PdfFile) GetPdf() []byte {
	if x != nil {
		return x.Pdf
	}
	return nil
}

type PageRange struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	Id            string                 `protobuf:"bytes,1,opt,name=id,proto3" json:"id,omitempty"`
	First         int32                  `protobuf:"varint,2,opt,name=first,proto3" json:"first,omitempty"`
	Last          int32                  `protobuf:"varint,3,opt,name=last,proto3" json:"last,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *PageRange) Reset() {
	*x = PageRange{}
	mi := &file_api_textbook_proto_msgTypes[4]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *PageRange) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*PageRange) ProtoMessage() {}

func (x *PageRange) ProtoReflect() protoreflect.Message {
	mi := &file_api_textbook_proto_msgTypes[4]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*PageRange) Descriptor() ([]byte, []int) {
	return file_api_textbook_proto_rawDescGZIP(), []int{4}
}

func (x *PageRange) GetId() string {
	if x != nil {
		return x.Id
	}
	return ""
}

func (x *PageRange) GetFirst() int32 {
	if x != nil {
		return x.First
	}
	return 0
}

func (x *PageRange) GetLast() int32 {
	if x != nil {
		return x.Last
	}
	return 0
}

type Page struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	Number        int32                  `protobuf:"varint,1,opt,name=number,proto3" json:"number,omitempty"`
	Source        string                 `protobuf:"bytes,2,opt,name=source,proto3" json:"source,omitempty"`
	RawText       string                 `protobuf:"bytes,3,opt,name=raw_text,json=rawText,proto3" json:"raw_text,omitempty"`
	CleanText     string                 `protobuf:"bytes,4,opt,name=clean_text,json=cleanText,proto3" json:"clean_text,omitempty"`
	Cleaned       bool                   `protobuf:"varint,5,opt,name=cleaned,proto3" json:"cleaned,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *Page) Reset() {
	*x = Page{}
	mi := &file_api_textbook_proto_msgTypes[5]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *Page) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*Page) ProtoMessage() {}

func (x *Page) ProtoReflect() protoreflect.Message {
	mi := &file_api_textbook_proto_msgTypes[5]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*Page) Descriptor() ([]byte, []int) {
	return file_api_textbook_proto_rawDescGZIP(), []int{5}
}

func (x *Page) GetNumber() int32 {
	if x != nil {
		return x.Number
	}
	return 0
}

func (x *Page) GetSource() string {
	if x != nil {
		return x.Source
	}
	return ""
}

func (x *Page) GetRawText() string {
	if x != nil {
		return x.RawText
	}
	return ""
}

func (x *Page) GetCleanText() string {
	if x != nil {
		return x.CleanText
	}
	return ""
}

func (x *Page) GetCleaned() bool {
	if x != nil {
		return x.Cleaned
	}
	return false
}

type PageList struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	Pages         []*Page                `protobuf:"bytes,1,rep,name=pages,proto3" json:"pages,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *PageList) Reset() {
	*x = PageList{}
	mi := &file_api_textbook_proto_msgTypes[6]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *PageList) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*PageList) ProtoMessage() {}

func (x *PageList) ProtoReflect() protoreflect.Message {
	mi := &file_api_textbook_proto_msgTypes[6]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (*PageList) Descriptor() ([]byte, []int) {
	return file_api_textbook_proto_rawDescGZIP(), []int{6}
}

func (x *PageList) GetPages() []*Page {
	if x != nil {
		return x.Pages
	}
	return nil
}

var File_api_textbook_proto protoreflect.FileDescriptor

const file_api_textbook_proto_rawDesc = "" +
	"\n" +
	"\x12api/textbook.proto\x12\vtextbook.v1\"7\n" +
	"\x06Upload\x12\x10\n" +
	"\x03pdf\x18\x01 \x01(\fR\x03pdf\x12\x1b\n" +
	"\tforce_ocr\x18\x02 \x01(\bR\bforceOcr\"\x1c\n" +
	"\n" +
	"DocumentID\x12\x0e\n" +
	"\x02id\x18\x01 \x01(\tR\x02id\"\x80\x01\n" +
	"\x0eDocumentStatus\x12\x16\n" +
	"\x06status\x18\x01 \x01(\tR\x06status\x12\x1f\n" +
	"\vpages_ready\x18\x02 \x01(\x05R\n" +
	"pagesReady\x12\x1f\n" +
	"\vpages_total\x18\x03 \x01(\x05R\n" +
	"pagesTotal\x12\x14\n" +
	"\x05error\x18\x04 \x01(\tR\x05error\"\x1b\n" +
	"\aPdfFile\x12\x10\n" +
	"\x03pdf\x18\x01 \x01(\fR\x03pdf\"E\n" +
	"\tPageRange\x12\x0e\n" +
	"\x02id\x18\x01 \x01(\tR\x02id\x12\x14\n" +
	"\x05first\x18\x02 \x01(\x05R\x05first\x12\x12\n" +
	"\x04last\x18\x03 \x01(\x05R\x04last\"\x8a\x01\n" +
	"\x04Page\x12\x16\n" +
	"\x06number\x18\x01 \x01(\x05R\x06number\x12\x16\n" +
	"\x06source\x18\x02 \x01(\tR\x06source\x12\x19\n" +
	"\braw_text\x18\x03 \x01(\tR\arawText\x12\x1d\n" +
	"\n" +
	"clean_text\x18\x04 \x01(\tR\tcleanText\x12\x18\n" +
	"\acleaned\x18\x05 \x01(\bR\acleaned\"3\n" +
	"\bPageList\x12'\n" +
	"\x05pages\x18\x01 \x03(\v2\x11.textbook.v1.PageR\x05pages2\x9a\x02\n" +
	"\tDocuments\x12>\n" +
	"\x0eUploadDocument\x12\x13.textbook.v1.Upload\x1a\x17.textbook.v1.DocumentID\x12I\n" +
	"\x11GetDocumentStatus\x12\x17.textbook.v1.DocumentID\x1a\x1b.textbook.v1.DocumentStatus\x12@\n" +
	"\x0fGetDocumentFile\x12\x17.textbook.v1.DocumentID\x1a\x14.textbook.v1.PdfFile\x12@\n" +
	"\x0fGetDocumentText\x12\x16.textbook.v1.PageRange\x1a\x15.textbook.v1.PageList2E\n" +
	"\bCleaning\x129\n" +
	"\bGetPages\x12\x16.textbook.v1.PageRange\x1a\x15.textbook.v1.PageListB\x12Z\x10textbook/api;apib\x06proto3"

var (
	file_api_textbook_proto_rawDescOnce sync.Once
	file_api_textbook_proto_rawDescData []byte
)

func file_api_textbook_proto_rawDescGZIP() []byte {
	file_api_textbook_proto_rawDescOnce.Do(func() {
		file_api_textbook_proto_rawDescData = protoimpl.X.CompressGZIP(unsafe.Slice(unsafe.StringData(file_api_textbook_proto_rawDesc), len(file_api_textbook_proto_rawDesc)))
	})
	return file_api_textbook_proto_rawDescData
}

var file_api_textbook_proto_msgTypes = make([]protoimpl.MessageInfo, 7)
var file_api_textbook_proto_goTypes = []any{
	(*Upload)(nil),
	(*DocumentID)(nil),
	(*DocumentStatus)(nil),
	(*PdfFile)(nil),
	(*PageRange)(nil),
	(*Page)(nil),
	(*PageList)(nil),
}
var file_api_textbook_proto_depIdxs = []int32{
	5,
	0,
	1,
	1,
	4,
	4,
	1,
	2,
	3,
	6,
	6,
	6,
	1,
	1,
	1,
	0,
}

func init() { file_api_textbook_proto_init() }
func file_api_textbook_proto_init() {
	if File_api_textbook_proto != nil {
		return
	}
	type x struct{}
	out := protoimpl.TypeBuilder{
		File: protoimpl.DescBuilder{
			GoPackagePath: reflect.TypeOf(x{}).PkgPath(),
			RawDescriptor: unsafe.Slice(unsafe.StringData(file_api_textbook_proto_rawDesc), len(file_api_textbook_proto_rawDesc)),
			NumEnums:      0,
			NumMessages:   7,
			NumExtensions: 0,
			NumServices:   2,
		},
		GoTypes:           file_api_textbook_proto_goTypes,
		DependencyIndexes: file_api_textbook_proto_depIdxs,
		MessageInfos:      file_api_textbook_proto_msgTypes,
	}.Build()
	File_api_textbook_proto = out.File
	file_api_textbook_proto_goTypes = nil
	file_api_textbook_proto_depIdxs = nil
}
