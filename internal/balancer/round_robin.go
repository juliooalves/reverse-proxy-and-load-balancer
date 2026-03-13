package balancer 

import (
	"net/url"
	"sync"
)
type RoundRobinBalancer struct{
   targets []*url.URL
	 mu      sync.Mutex
	 current int
}
func NewRoundRobin(urls []string)(*RoundRobinBalancer, error){
     var targets []*url.URL
	   for _, u := range urls{
        parsed, err := url.Parse(u)
				if err != nil {
				  	return nil, err
				}
				targets= append(targets, 	parsed)
		 }
		 return &RoundRobinBalancer{targets: targets}, nil
}

func (rr *RoundRobinBalancer) GetNext() *url.URL{
      rr.mu.Lock()
			defer rr.mu.Unlock()
			target := rr.targets[rr.current]
			rr.current = (rr.current + 1 )% len(rr.targets)
			return target
}
