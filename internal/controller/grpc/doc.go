// Package grpc 是 gRPC 协议适配层（占位）。
//
// 职责（AIDOC §8.1）：gRPC 接入；与 REST 可共享同一 Usecase 主包接口。
// 只做协议转换与调用，不写业务规则；不直接依赖 Repo 实现。
//
// 示例：
//
//	package grpc
//
//	type TaskServer struct {
//		tasks usecase.TaskUseCase
//		// UnimplementedTaskServiceServer
//	}
//
//	func NewTaskServer(tasks usecase.TaskUseCase) *TaskServer {
//		return &TaskServer{tasks: tasks}
//	}
//
//	func (s *TaskServer) ListTasks(ctx context.Context, req *pb.ListTasksRequest) (*pb.ListTasksReply, error) {
//		items, err := s.tasks.List(ctx)
//		if err != nil {
//			return nil, statusFromEcode(err) // 映射 ecode → gRPC status
//		}
//		return &pb.ListTasksReply{Items: items}, nil
//	}
package grpc
