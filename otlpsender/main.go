package main

import (
	"bytes"
	"context"
	"flag"
	"fmt"
	"io"
	"log"
	"net/http"
	"strings"
	"time"

	collogspb "go.opentelemetry.io/proto/otlp/collector/logs/v1"
	commonpb "go.opentelemetry.io/proto/otlp/common/v1"
	logspb "go.opentelemetry.io/proto/otlp/logs/v1"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/proto"
)

func main() {
	useHTTP := flag.Bool("http", false, "use HTTP for sending OTLP")
	useGRPC := flag.Bool("grpc", false, "use gRPC for sending OTLP (default)")
	numLogs := flag.Int("n", 1, "number of dummy logs to send per interval")
	endpoint := flag.String("otlp-endpoint", "localhost:4317", "OTLP endpoint")
	flag.Parse()

	if !*useHTTP && !*useGRPC {
		*useGRPC = true
	}

	req := createDummyLogRequest(*numLogs)

	ticker := time.NewTicker(15 * time.Second)
	defer ticker.Stop()

	sendAndDump(*useHTTP, *endpoint, req)

	for range ticker.C {
		sendAndDump(*useHTTP, *endpoint, req)
	}
}

func createDummyLogRequest(n int) *collogspb.ExportLogsServiceRequest {
	var logRecords []*logspb.LogRecord
	for i := 0; i < n; i++ {
		logRecords = append(logRecords, &logspb.LogRecord{
			Body: &commonpb.AnyValue{
				Value: &commonpb.AnyValue_StringValue{
					StringValue: fmt.Sprintf("dummy log message %d", i),
				},
			},
		})
	}

	return &collogspb.ExportLogsServiceRequest{
		ResourceLogs: []*logspb.ResourceLogs{
			{
				ScopeLogs: []*logspb.ScopeLogs{
					{
						LogRecords: logRecords,
					},
				},
			},
		},
	}
}

func sendAndDump(useHTTP bool, endpoint string, req *collogspb.ExportLogsServiceRequest) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if useHTTP {
		sendHTTP(ctx, endpoint, req)
	} else {
		sendGRPC(ctx, endpoint, req)
	}
}

func sendHTTP(ctx context.Context, endpoint string, req *collogspb.ExportLogsServiceRequest) {
	data, err := proto.Marshal(req)
	if err != nil {
		log.Printf("Failed to marshal proto: %v", err)
		return
	}

	url := endpoint
	if !strings.HasPrefix(url, "http://") && !strings.HasPrefix(url, "https://") {
		url = "http://" + url
	}
	if !strings.HasSuffix(url, "/v1/logs") {
		url = strings.TrimRight(url, "/") + "/v1/logs"
	}

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(data))
	if err != nil {
		log.Printf("Failed to create HTTP request: %v", err)
		return
	}

	httpReq.Header.Set("Content-Type", "application/x-protobuf")

	client := &http.Client{}
	resp, err := client.Do(httpReq)
	if err != nil {
		log.Printf("HTTP request failed: %v", err)
		return
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)

	fmt.Printf("--- HTTP Response ---\n")
	fmt.Printf("Status Code: %d %s\n", resp.StatusCode, http.StatusText(resp.StatusCode))
	fmt.Printf("Retry-After: %s\n", resp.Header.Get("Retry-After"))
	fmt.Printf("Body: %s\n", string(body))
	fmt.Println("---------------------")
}

func sendGRPC(ctx context.Context, endpoint string, req *collogspb.ExportLogsServiceRequest) {
	conn, err := grpc.NewClient(endpoint, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Printf("Failed to connect via gRPC: %v", err)
		return
	}
	defer conn.Close()

	client := collogspb.NewLogsServiceClient(conn)

	var header metadata.MD
	var trailer metadata.MD

	_, err = client.Export(ctx, req, grpc.Header(&header), grpc.Trailer(&trailer))

	fmt.Printf("--- gRPC Response ---\n")
	if err != nil {
		st, _ := status.FromError(err)
		fmt.Printf("Status Code: %s (%d)\n", st.Code().String(), st.Code())
		fmt.Printf("Error Message: %s\n", st.Message())
	} else {
		fmt.Printf("Status Code: OK (0)\n")
	}

	// Check Retry-After in headers or trailers
	retryAfter := getMetadataValue(header, "retry-after")
	if retryAfter == "" {
		retryAfter = getMetadataValue(trailer, "retry-after")
	}
	fmt.Printf("Retry-After: %s\n", retryAfter)
	fmt.Println("---------------------")
}

func getMetadataValue(md metadata.MD, key string) string {
	vals := md.Get(key)
	if len(vals) > 0 {
		return vals[0]
	}
	return ""
}
