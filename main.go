package main

import (
	"context"
	"fmt"
	"log"
	"time"
)


type key string

type Response struct {
	value int
	err   error
}

const contextKey key = "foo"


func main() {
	start := time.Now()
	
	
	ctx := context.WithValue(context.Background(), contextKey, "bar") // pass reqId, correlationId etc.
	
	userID := 10
	val, err := fetchUserData(ctx, userID)
	
	if err != nil {
		log.Fatal(err)
	}
	
	fmt.Println("Result : ", val)

	fmt.Println("Took : ", time.Since(start))
}

func fetchUserData(ctx context.Context, userID int) (int, error) {
	contextVal := ctx.Value(contextKey)
	fmt.Println(contextVal)
	
	ctx, cancel := context.WithTimeout(ctx, time.Millisecond * 200)
	defer cancel()
	
	respCh := make(chan Response)
	
	go func() {
		val, err := fetchThirdPartyStuffWhichCanBeSlow()
		
		respCh <- Response{
			value: val,
			err: err,
		}
	}()
	
	for {
		select {
		case <-ctx.Done():
			return 0, fmt.Errorf("It took so much time to load.")
		case resp := <-respCh:
			return resp.value, resp.err
		}
	}
	
}

func fetchThirdPartyStuffWhichCanBeSlow() (int, error) {
	time.Sleep(time.Millisecond * 151)
	
	return 777, nil
}