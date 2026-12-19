package runtime

import (
	"context"
	"log"
	"sync"

	"github.com/EliteZ19/orclet/internals/config"
	"github.com/EliteZ19/orclet/internals/worker"
)

func WorkerRuntime(ctx context.Context, cfg *config.Config) error {
	address, err := worker.RegisterNode(ctx, cfg) 
	if err != nil {
		log.Printf("%v", err)
		return nil
	}

	log.Printf("Registered Successfully")

	cfg.Address = address

	wg := sync.WaitGroup{}
	wg.Go(func() {
		worker.SendHeartBeat(ctx, cfg)
	})

	// NOTE: closing servers
	<-ctx.Done()

	wg.Wait()

	return nil
}
