// Package main is the entry point for the PlayFluxor QuickStart server.
//
// It spins up a high-performance fasthttp server with two routes:
//   - GET /ping  — minimal benchmark endpoint
//   - GET /dashboard — realtime observability dashboard
//
// A zero-leak IO-bound worker pool is included to demonstrate PlayFluxor's
// concurrency model.
package main

import (
	"log"
	"sync"
	"sync/atomic"

	"github.com/caokhang91/playfluxor-quickstart/dashboard"
	"github.com/valyala/fasthttp"
)

// workerPool is a fixed-size pool that processes IO-bound tasks from a channel.
type workerPool struct {
	tasks   chan func()
	workers int
	wg      sync.WaitGroup
}

func newWorkerPool(workers, queueSize int) *workerPool {
	wp := &workerPool{
		tasks:   make(chan func(), queueSize),
		workers: workers,
	}
	for i := 0; i < workers; i++ {
		wp.wg.Add(1)
		go wp.run()
	}
	return wp
}

func (wp *workerPool) run() {
	defer wp.wg.Done()
	for task := range wp.tasks {
		atomic.AddInt64(&dashboard.QueueCounter, -1)
		task()
	}
}

// Submit enqueues a task. Returns false if the queue is full.
func (wp *workerPool) Submit(task func()) bool {
	select {
	case wp.tasks <- task:
		atomic.AddInt64(&dashboard.QueueCounter, 1)
		return true
	default:
		return false
	}
}

// Stop closes the task channel and waits for all workers to finish.
func (wp *workerPool) Stop() {
	close(wp.tasks)
	wp.wg.Wait()
}

var pool *workerPool

func requestHandler(ctx *fasthttp.RequestCtx) {
	switch string(ctx.Path()) {
	case "/ping":
		handlePing(ctx)
	case "/dashboard":
		handleDashboard(ctx)
	default:
		ctx.SetStatusCode(fasthttp.StatusNotFound)
		ctx.SetBodyString("404 Not Found")
	}
}

func handlePing(ctx *fasthttp.RequestCtx) {
	pool.Submit(func() {}) // demonstrate worker pool usage
	ctx.SetContentType("text/plain; charset=utf-8")
	ctx.SetBodyString("pong")
}

func handleDashboard(ctx *fasthttp.RequestCtx) {
	m := dashboard.Collect()
	ctx.SetContentType("text/html; charset=utf-8")
	ctx.SetBodyString(dashboard.HTMLPage(m))
}

func main() {
	pool = newWorkerPool(64, 4096)
	defer pool.Stop()

	log.Println("PlayFluxor QuickStart")
	log.Println("  HTTP server  → http://localhost:8080")
	log.Println("  Dashboard    → http://localhost:8080/dashboard")
	log.Println("  Ping         → http://localhost:8080/ping")

	if err := fasthttp.ListenAndServe(":8080", requestHandler); err != nil {
		log.Fatalf("server error: %v", err)
	}
}
