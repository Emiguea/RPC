package main

import (
	"context"
	"fmt"
	"log"
	"net"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	"github.com/rpc-framework/pool"
	"github.com/rpc-framework/protocol"
	"github.com/rpc-framework/registry"
	"github.com/rpc-framework/rpc"
	"github.com/rpc-framework/transport"
)

type Arith struct{}

type Args struct {
	A, B int
}

type Reply struct {
	C int
}

func (t *Arith) Multiply(args *Args, reply *Reply) error {
	reply.C = args.A * args.B
	return nil
}

func (t *Arith) Add(args *Args, reply *Reply) error {
	reply.C = args.A + args.B
	return nil
}

func (t *Arith) Subtract(args *Args, reply *Reply) error {
	reply.C = args.A - args.B
	return nil
}

func (t *Arith) Divide(args *Args, reply *Reply) error {
	if args.B == 0 {
		return fmt.Errorf("divide by zero")
	}
	reply.C = args.A / args.B
	return nil
}

func startRegistryServer(addr string, wg *sync.WaitGroup) {
	defer wg.Done()

	registryMemory := registry.NewMemoryRegistry()
	server := registry.NewHTTPServer(registryMemory, addr)

	fmt.Printf("Registry server starting on %s...\n", addr)
	if err := server.Start(); err != nil {
		log.Fatalf("Registry server error: %v", err)
	}
}

func startRPCServer(protocol, addr, registryAddr string, serviceName string, wg *sync.WaitGroup) {
	defer wg.Done()

	server := rpc.NewServer()

	arith := new(Arith)
	if err := server.Register(arith); err != nil {
		log.Fatalf("Register error: %v", err)
	}

	registryClient := registry.NewHTTPClient(registryAddr)
	instanceID := fmt.Sprintf("%s-%d", serviceName, time.Now().UnixNano())

	host, portStr, err := net.SplitHostPort(addr)
	if err != nil {
		log.Fatalf("Invalid address: %v", err)
	}

	var port int
	fmt.Sscanf(portStr, "%d", &port)

	instance := &registry.ServiceInstance{
		ID:          instanceID,
		ServiceName: serviceName,
		Address:     host,
		Port:        port,
		Protocol:    protocol,
		Weight:      1,
		Status:      registry.StatusHealthy,
	}

	if err := registryClient.Register(instance); err != nil {
		log.Printf("Warning: Failed to register service: %v", err)
	}

	go func() {
		ticker := time.NewTicker(10 * time.Second)
		defer ticker.Stop()
		for range ticker.C {
			registryClient.Heartbeat(serviceName, instanceID)
		}
	}()

	fmt.Printf("RPC Server (%s) starting on %s, service: %s...\n", protocol, addr, serviceName)

	if protocol == transport.ProtocolTCP {
		listener, err := net.Listen("tcp", addr)
		if err != nil {
			log.Fatalf("Listen error: %v", err)
		}
		defer listener.Close()

		for {
			conn, err := listener.Accept()
			if err != nil {
				continue
			}
			go server.ServeConn(conn)
		}
	} else {
		rpcServer := transport.NewRPCServer(protocol, addr)
		rpcServer.Register(arith)
		rpcServer.Start()
	}
}

func startClientExample(registryAddr string) {
	time.Sleep(2 * time.Second)

	config := pool.DefaultPoolConfig
	poolManager := pool.NewPoolManager(config)
	defer poolManager.Shutdown()

	registryClient := registry.NewHTTPClient(registryAddr)

	instances, err := registryClient.Discover("Arith")
	if err != nil {
		log.Fatalf("Discover error: %v", err)
	}

	if len(instances) == 0 {
		log.Fatal("No instances available")
	}

	instance := instances[0]
	addr := fmt.Sprintf("%s:%d", instance.Address, instance.Port)
	protocol := instance.Protocol

	fmt.Printf("Connecting to %s://%s...\n", protocol, addr)

	connPool := poolManager.GetPool(addr, protocol)
	client, err := pool.NewPooledClient(connPool)
	if err != nil {
		log.Fatalf("Dial error: %v", err)
	}
	defer client.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	args := &Args{A: 7, B: 8}
	reply := &Reply{}

	fmt.Printf("\n=== Testing Arith.Multiply ===\n")
	fmt.Printf("Calling Arith.Multiply(%d, %d)...\n", args.A, args.B)
	if err := client.Call(ctx, "Arith.Multiply", args, reply); err != nil {
		log.Fatalf("Call error: %v", err)
	}
	fmt.Printf("Result: %d * %d = %d\n", args.A, args.B, reply.C)

	args = &Args{A: 15, B: 3}
	fmt.Printf("\n=== Testing Arith.Add ===\n")
	fmt.Printf("Calling Arith.Add(%d, %d)...\n", args.A, args.B)
	if err := client.Call(ctx, "Arith.Add", args, reply); err != nil {
		log.Fatalf("Call error: %v", err)
	}
	fmt.Printf("Result: %d + %d = %d\n", args.A, args.B, reply.C)

	args = &Args{A: 20, B: 5}
	fmt.Printf("\n=== Testing Arith.Subtract ===\n")
	fmt.Printf("Calling Arith.Subtract(%d, %d)...\n", args.A, args.B)
	if err := client.Call(ctx, "Arith.Subtract", args, reply); err != nil {
		log.Fatalf("Call error: %v", err)
	}
	fmt.Printf("Result: %d - %d = %d\n", args.A, args.B, reply.C)

	args = &Args{A: 100, B: 4}
	fmt.Printf("\n=== Testing Arith.Divide ===\n")
	fmt.Printf("Calling Arith.Divide(%d, %d)...\n", args.A, args.B)
	if err := client.Call(ctx, "Arith.Divide", args, reply); err != nil {
		log.Fatalf("Call error: %v", err)
	}
	fmt.Printf("Result: %d / %d = %d\n", args.A, args.B, reply.C)

	args = &Args{A: 10, B: 0}
	fmt.Printf("\n=== Testing Arith.Divide by zero ===\n")
	fmt.Printf("Calling Arith.Divide(%d, %d)...\n", args.A, args.B)
	if err := client.Call(ctx, "Arith.Divide", args, reply); err != nil {
		fmt.Printf("Expected error: %v\n", err)
	} else {
		fmt.Printf("Unexpected success: %d\n", reply.C)
	}

	fmt.Println("\n=== All tests completed ===")
}

func main() {
	printBanner()

	registryAddr := "localhost:8500"
	rpcAddr1 := "localhost:8080"
	rpcAddr2 := "localhost:8081"

	var wg sync.WaitGroup

	wg.Add(1)
	go startRegistryServer(registryAddr, &wg)

	wg.Add(1)
	go startRPCServer(transport.ProtocolTCP, rpcAddr1, registryAddr, "Arith", &wg)

	wg.Add(1)
	go startRPCServer(transport.ProtocolTCP, rpcAddr2, registryAddr, "Arith", &wg)

	go startClientExample(registryAddr)

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	<-sigChan
	fmt.Println("\nShutting down...")
}

func printBanner() {
	banner := `
╔══════════════════════════════════════════════════════════════════╗
║                                                                    ║
║   ██████╗ ██████╗  ██████╗      ███████╗██████╗  █████╗ ███╗   ███╗███████╗██╗    ██╗ ██████╗ ██████╗ ██╗  ██╗   ║
║   ██╔══██╗██╔══██╗██╔═══██╗     ██╔════╝██╔══██╗██╔══██╗████╗ ████║██╔════╝██║    ██║██╔═══██╗██╔══██╗██║ ██╔╝   ║
║   ██████╔╝██████╔╝██║   ██║     █████╗  ██████╔╝███████║██╔████╔██║█████╗  ██║ █╗ ██║██║   ██║██████╔╝█████╔╝    ║
║   ██╔══██╗██╔══██╗██║   ██║     ██╔══╝  ██╔══██╗██╔══██║██║╚██╔╝██║██╔══╝  ██║███╗██║██║   ██║██╔══██╗██╔═██╗    ║
║   ██║  ██║██║  ██║╚██████╔╝     ██║     ██║  ██║██║  ██║██║ ╚═╝ ██║███████╗╚███╔███╔╝╚██████╔╝██║  ██║██║  ██╗   ║
║   ╚═╝  ╚═╝╚═╝  ╚═╝ ╚═════╝      ╚═╝     ╚═╝  ╚═╝╚═╝  ╚═╝╚═╝     ╚═╝╚══════╝ ╚══╝╚══╝  ╚═════╝ ╚═╝  ╚═╝╚═╝  ╚═╝   ║
║                                                                    ║
║   ┌──────────────────────────────────────────────────────────────┐ ║
║   │  Core Features:                                               │ ║
║   │  ✅ Custom Protocol Header (Gob Serialization)               │ ║
║   │  ✅ TCP/HTTP Dual Protocol Support                           │ ║
║   │  ✅ Service Registry & Discovery                             │ ║
║   │  ✅ Connection Pool with Heartbeat                           │ ║
║   │  ✅ Circuit Breaker & Retry Policy                           │ ║
║   │  ✅ Raft Consensus (Simple Implementation)                   │ ║
║   │  ✅ Dynamic Proxy Generation                                 │ ║
║   └──────────────────────────────────────────────────────────────┘ ║
║                                                                    ║
╚══════════════════════════════════════════════════════════════════╝
`
	fmt.Println(banner)
}
