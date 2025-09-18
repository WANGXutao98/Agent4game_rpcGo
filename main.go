package main

import (
	"context"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gorilla/websocket"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"go.uber.org/zap"
	"google.golang.org/grpc"
	"google.golang.org/grpc/health"
	"google.golang.org/grpc/health/grpc_health_v1"
	"google.golang.org/grpc/reflection"
	"google.golang.org/grpc/status"

	yourPB "your/project/path/proto/gen/go/your/service"
	yourService "your/project/path/service"
	yourConstants "your/project/path/constants"
)

var logger *zap.Logger

func init() {
	var err error
	logger, err = zap.NewProduction()
	if err != nil {
		panic("日志初始化失败: " + err.Error())
	}
	defer logger.Sync()
}

func main() {
	grpcAddr := yourConstants.GRPCServerAddr
	wsAddr := yourConstants.WSServerAddr
	shutdownTimeout := yourConstants.DefaultShutdownTimeout

	go startMetricsServer(yourConstants.MetricsAddr)

	go startWebSocketServer(wsAddr)

	grpcServer := grpc.NewServer(
		grpc.UnaryInterceptor(unaryLogInterceptor),
	)

	yourPB.RegisterYourFirstServiceServer(
		grpcServer,
		&yourService.FirstServiceImpl{
			Logger: logger,
		},
	)
	yourPB.RegisterYourProxyServiceServer(
		grpcServer,
		&yourService.ProxyServiceImpl{Logger: logger},
	)

	healthServer := health.NewServer()
	grpc_health_v1.RegisterHealthServer(grpcServer, healthServer)
	healthServer.SetServingStatus("your.service.FirstService", grpc_health_v1.HealthCheckResponse_SERVING)

	if yourConstants.EnableGRPCReflection {
		reflection.Register(grpcServer)
		logger.Info("GRPC反射功能已启用（仅建议开发环境使用）")
	}

	lis, err := net.Listen("tcp", grpcAddr)
	if err != nil {
		logger.Fatal("GRPC监听启动失败", zap.String("地址", grpcAddr), zap.Error(err))
	}
	logger.Info("GRPC服务已启动", zap.String("监听地址", grpcAddr))

	go func() {
		if err := grpcServer.Serve(lis); err != nil && err != grpc.ErrServerStopped {
			logger.Fatal("GRPC服务运行失败", zap.Error(err))
		}
	}()

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
	<-sigChan

	logger.Info("开始优雅停机", zap.Duration("超时时间", time.Duration(shutdownTimeout)*time.Second))

	grpcServer.GracefulStop()
	for i := 0; i < shutdownTimeout; i++ {
		activeReqCount := yourService.GetActiveRequestCount()
		logger.Info("优雅停机中", zap.Int("剩余活跃请求数", activeReqCount), zap.Int("剩余秒数", shutdownTimeout-i))

		if activeReqCount == 0 {
			break
		}
		time.Sleep(time.Second)
	}

	stopWebSocketServer()

	logger.Info("优雅停机完成，服务已退出")
}

func unaryLogInterceptor(
	ctx context.Context,
	req interface{},
	info *grpc.UnaryServerInfo,
	handler grpc.UnaryHandler,
) (resp interface{}, err error) {
	startTime := time.Now()
	resp, err = handler(ctx, req)
	duration := time.Since(startTime)
	logFields := []zap.Field{
		zap.String("service_method", info.FullMethod),
		zap.Duration("耗时", duration),
		zap.Bool("请求成功", err == nil),
	}
	if err != nil {
		statusErr, ok := status.FromError(err)
		if ok {
			logFields = append(logFields,
				zap.String("错误码", statusErr.Code().String()),
				zap.String("错误信息", statusErr.Message()),
			)
		} else {
			logFields = append(logFields, zap.String("错误信息", err.Error()))
		}
		logger.Error("GRPC请求处理失败", logFields...)
	} else {
		logger.Info("GRPC请求处理成功", logFields...)
	}
	return resp, err
}

func startMetricsServer(metricsAddr string) {
	if metricsAddr == "" {
		logger.Warn("监控服务地址未配置，不启动监控")
		return
	}
	http.Handle("/metrics", promhttp.Handler())
	logger.Info("监控服务已启动", zap.String("地址", "http://"+metricsAddr+"/metrics"))
	if err := http.ListenAndServe(metricsAddr, nil); err != nil && err != http.ErrServerClosed {
		logger.Error("监控服务运行失败", zap.Error(err))
	}
}

var wsUpgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		return true
	},
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
}

var wsQuitChan = make(chan struct{})
var wsServer *http.Server

func startWebSocketServer(wsAddr string) {
	if wsAddr == "" {
		logger.Warn("WebSocket服务地址未配置，不启动WS服务")
		return
	}
	wsHandler := &yourService.YourWebSocketServiceImpl{
		Logger:   logger,
		QuitChan: wsQuitChan,
	}
	http.HandleFunc(yourConstants.WSPath, wsHandler.HandleWS)

	wsServer = &http.Server{Addr: wsAddr}
	logger.Info("WebSocket服务已启动", zap.String("地址", wsAddr), zap.String("路径", yourConstants.WSPath))
	
	go func() {
		<-wsQuitChan
		logger.Info("开始停止WebSocket服务")
		ctx, cancel := context.WithTimeout(context.Background(), time.Duration(yourConstants.DefaultShutdownTimeout)*time.Second)
		defer cancel()
		if err := wsServer.Shutdown(ctx); err != nil {
			logger.Error("WebSocket服务停止失败", zap.Error(err))
		}
	}()

	if err := wsServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		logger.Error("WebSocket服务运行失败", zap.Error(err))
	}
}

func stopWebSocketServer() {
	close(wsQuitChan)
}