package constants

import (
	"fmt"
	"os"
	"strconv"
	"time"
)

var DevMode = os.Getenv("DEV_MODE") == "true"

// InstanceID names this process in the claims and leases replicas share.
var InstanceID = func() string {
	host, _ := os.Hostname()
	return fmt.Sprintf("%s-%d", host, time.Now().UnixNano())
}()

var (
	SchedulerEnabled           = os.Getenv("SCHEDULER_ENABLED") == "true"
	SchedulerConcurrentWorkers int
)

func init() {
	SchedulerConcurrentWorkers, _ = strconv.Atoi(MustGetEnv("SCHEDULER_CONCURRENT_WORKERS", func() bool { return !SchedulerEnabled }))
}
