package svc

import (
	"context"
	"errors"
	"fmt"
	"time"

	"golang.org/x/sys/windows/svc"
)

type workerFunc func(context.Context) error

type OrcletService struct {
	RunWorker workerFunc
}

func (o *OrcletService) Execute(arsg []string, requests <-chan svc.ChangeRequest, statuses chan<- svc.Status) (bool, uint32) {
	statuses <- svc.Status{State: svc.StartPending}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	result := make(chan error, 1)

	go func() {
		result <- o.RunWorker(ctx)
	}()

	statuses <- svc.Status{
		State:   svc.Running,
		Accepts: svc.AcceptStop | svc.AcceptShutdown,
	}

	for {
		select {
		case err := <-result:
			if err != nil && !errors.Is(err, context.Canceled) {
				return false, 1
			}
			return false, 0
		case request := <-requests:
			switch request.Cmd {
			case svc.Interrogate:
				statuses <- request.CurrentStatus
			case svc.Stop, svc.Shutdown:
				statuses <- svc.Status{
					State:    svc.StopPending,
					WaitHint: 10000,
				}

				select {
				case err := <-result:
					if err != nil && !errors.Is(err, context.Canceled) {
						return false, 1
					}
					return false, 0
				case <-time.After(10 * time.Second):
					return false, 1
				}
			default:
				fmt.Printf("Unsupported service request: %v\n", request.Cmd)
			}
		}
	}
}
