// Code generated from hello.proto contract for reproducible builds without requiring local protoc.

package hellov1

import (
	"reflect"
	"sync"

	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/runtime/protoimpl"
	"google.golang.org/protobuf/types/descriptorpb"
)

const (
	// Verify that this generated code is sufficiently up-to-date.
	_ = protoimpl.EnforceVersion(20 - protoimpl.MinVersion)
	// Verify that runtime/protoimpl is sufficiently up-to-date.
	_ = protoimpl.EnforceVersion(protoimpl.MaxVersion - 20)
)

// HelloRequest contiene el nombre que envia el cliente.
type HelloRequest struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	Name          string                 `protobuf:"bytes,1,opt,name=name,proto3" json:"name,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *HelloRequest) Reset() {
	*x = HelloRequest{}
	mi := &file_hello_proto_msgTypes[0]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *HelloRequest) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*HelloRequest) ProtoMessage() {}

func (x *HelloRequest) ProtoReflect() protoreflect.Message {
	mi := &file_hello_proto_msgTypes[0]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (x *HelloRequest) GetName() string {
	if x != nil {
		return x.Name
	}
	return ""
}

// HelloResponse contiene el saludo devuelto por el servidor.
type HelloResponse struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	Message       string                 `protobuf:"bytes,1,opt,name=message,proto3" json:"message,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *HelloResponse) Reset() {
	*x = HelloResponse{}
	mi := &file_hello_proto_msgTypes[1]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *HelloResponse) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*HelloResponse) ProtoMessage() {}

func (x *HelloResponse) ProtoReflect() protoreflect.Message {
	mi := &file_hello_proto_msgTypes[1]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

func (x *HelloResponse) GetMessage() string {
	if x != nil {
		return x.Message
	}
	return ""
}

var File_hello_proto protoreflect.FileDescriptor

var file_hello_proto_msgTypes = make([]protoimpl.MessageInfo, 2)
var file_hello_proto_goTypes = []any{
	(*HelloRequest)(nil),  // 0: hello.v1.HelloRequest
	(*HelloResponse)(nil), // 1: hello.v1.HelloResponse
}
var file_hello_proto_depIdxs = []int32{
	0, // 0: hello.v1.Greeter.SayHello:input_type -> hello.v1.HelloRequest
	1, // 1: hello.v1.Greeter.SayHello:output_type -> hello.v1.HelloResponse
	1, // [1:2] is the sub-list for method output_type
	0, // [0:1] is the sub-list for method input_type
	0, // [0:0] is the sub-list for extension type_name
	0, // [0:0] is the sub-list for extension extendee
	0, // [0:0] is the sub-list for field type_name
}

var initOnce sync.Once

func init() { file_hello_proto_init() }

func file_hello_proto_init() {
	initOnce.Do(func() {
		syntax := "proto3"
		fileName := "hello.proto"
		pkgName := "hello.v1"
		goPkg := "artesanal-go/10-networking-communication/grpc-protobuf/hellov1"

		reqName := "HelloRequest"
		fieldName := "name"
		fieldJsonName := "name"
		fieldOne := int32(1)
		strType := descriptorpb.FieldDescriptorProto_TYPE_STRING
		optLabel := descriptorpb.FieldDescriptorProto_LABEL_OPTIONAL

		respName := "HelloResponse"
		msgFieldName := "message"
		msgFieldJson := "message"

		svcName := "Greeter"
		methodName := "SayHello"
		inType := ".hello.v1.HelloRequest"
		outType := ".hello.v1.HelloResponse"

		fdp := &descriptorpb.FileDescriptorProto{
			Name:    &fileName,
			Package: &pkgName,
			Syntax:  &syntax,
			Options: &descriptorpb.FileOptions{GoPackage: &goPkg},
			MessageType: []*descriptorpb.DescriptorProto{
				{
					Name: &reqName,
					Field: []*descriptorpb.FieldDescriptorProto{
						{
							Name:     &fieldName,
							Number:   &fieldOne,
							Label:    &optLabel,
							Type:     &strType,
							JsonName: &fieldJsonName,
						},
					},
				},
				{
					Name: &respName,
					Field: []*descriptorpb.FieldDescriptorProto{
						{
							Name:     &msgFieldName,
							Number:   &fieldOne,
							Label:    &optLabel,
							Type:     &strType,
							JsonName: &msgFieldJson,
						},
					},
				},
			},
			Service: []*descriptorpb.ServiceDescriptorProto{
				{
					Name: &svcName,
					Method: []*descriptorpb.MethodDescriptorProto{
						{
							Name:       &methodName,
							InputType:  &inType,
							OutputType: &outType,
						},
					},
				},
			},
		}

		rawDesc, err := proto.Marshal(fdp)
		if err != nil {
			panic(err)
		}

		out := protoimpl.TypeBuilder{
			File: protoimpl.DescBuilder{
				GoPackagePath: reflect.TypeOf(HelloRequest{}).PkgPath(),
				RawDescriptor: rawDesc,
				NumEnums:      0,
				NumMessages:   2,
				NumExtensions: 0,
				NumServices:   1,
			},
			GoTypes:           file_hello_proto_goTypes,
			DependencyIndexes: file_hello_proto_depIdxs,
			MessageInfos:      file_hello_proto_msgTypes,
		}.Build()
		File_hello_proto = out.File
	})
}
