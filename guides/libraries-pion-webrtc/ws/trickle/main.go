package main

import (
	"fmt"
	"sync"
	"time"

	"github.com/pion/webrtc/v4"

	"example.com/pion/pair"
)

// line carries candidates to one side. With queue set, it holds them back
// until that side has the other's description.
type line struct {
	to    *webrtc.PeerConnection
	queue bool

	mu      sync.Mutex
	ready   bool
	waiting []webrtc.ICECandidateInit
	refused sync.Once
}

func (l *line) add(c webrtc.ICECandidateInit) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.queue && !l.ready {
		l.waiting = append(l.waiting, c)
		return
	}
	if err := l.to.AddICECandidate(c); err != nil {
		l.refused.Do(func() { fmt.Println("  candidate refused:", err) })
	}
}

func (l *line) descriptionSet() {
	l.mu.Lock()
	l.ready = true
	waiting := l.waiting
	l.mu.Unlock()
	for _, c := range waiting {
		l.add(c)
	}
}

func attempt(queue bool) {
	offerer, answerer := pair.New()
	defer offerer.Close()
	defer answerer.Close()
	if _, err := offerer.CreateDataChannel("chat", nil); err != nil {
		panic(err)
	}

	toAnswerer := &line{to: answerer, queue: queue}
	toOfferer := &line{to: offerer, queue: queue}
	offerer.OnICECandidate(func(c *webrtc.ICECandidate) {
		if c != nil {
			toAnswerer.add(c.ToJSON())
		}
	})
	answerer.OnICECandidate(func(c *webrtc.ICECandidate) {
		if c != nil {
			toOfferer.add(c.ToJSON())
		}
	})

	// Each description takes a second to arrive, like a slow signaling server.
	offer, _ := offerer.CreateOffer(nil)
	offerer.SetLocalDescription(offer)
	time.Sleep(time.Second)
	answerer.SetRemoteDescription(offer)
	toAnswerer.descriptionSet()

	answer, _ := answerer.CreateAnswer(nil)
	answerer.SetLocalDescription(answer)
	time.Sleep(time.Second)
	offerer.SetRemoteDescription(answer)
	toOfferer.descriptionSet()

	time.Sleep(5 * time.Second)
	fmt.Println("  after 5 seconds the offerer is", offerer.ConnectionState())
}

func main() {
	fmt.Println("candidates sent as soon as they are found:")
	attempt(false)
	fmt.Println("candidates held until the other side has the description:")
	attempt(true)
}
