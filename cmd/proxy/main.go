package main

import (
	"github.com/juliooalves/reverse-proxy-and-load-balancer/internal/proxy"
	"github.com/juliooalves/reverse-proxy-and-load-balancer/internal/balancer"
	"fmt"
	"log"
	"net/http"
)

func main(){
    backends := []string{
			"http://localhost:3000", 
			"http://localhost:3001",
			"http://localhost:3002",
			"http://localhost:3003",
		}
    rr, err := balancer.NewRoundRobin(backends)
		if err != nil{
			  log.Fatal("Error occured when executing round robin action:", err)

		}
    handler := &proxy.ProxyHandler{
			     Balancer: rr,
		}

		port := ":8080"
		fmt.Println("Initianting Server...")

		if err := http.ListenAndServe(port, handler); err != nil{
			log.Fatal(err)
		}


}
