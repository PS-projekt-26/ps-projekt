// Paket klepecpb vsebuje sporočila in storitev gRPC za shrambo nalog.
// Datoteki klepec.pb.go in klepec_grpc.pb.go ustvari prevajalnik protoc iz datoteke klepec.proto.
package klepec

//go:generate protoc --go_out=. --go_opt=paths=source_relative --go-grpc_out=. --go-grpc_opt=paths=source_relative klepec.proto
