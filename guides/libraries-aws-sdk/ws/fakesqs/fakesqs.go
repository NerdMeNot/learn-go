// Package fakesqs is a stand-in for Amazon SQS, so the programs on this page
// can run without an AWS account. It speaks just enough of the SQS wire
// protocol (JSON over HTTP, one POST per call) for four operations, keeps
// messages in memory, and remembers every request it was sent.
package fakesqs

import (
	"crypto/md5"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
)

// Request is what the stand-in saw for one call.
type Request struct {
	Target        string // for example AmazonSQS.SendMessage
	Authorization string // the Authorization header the SDK signed the request with
}

type message struct {
	id, body string
	deleted  bool
}

// Queue is one fake queue behind a real HTTP server on the loopback address.
type Queue struct {
	*httptest.Server
	Name string

	mu       sync.Mutex
	messages []*message
	requests []Request
}

// Start launches the stand-in and a queue called name.
func Start(name string) *Queue {
	q := &Queue{Name: name}
	q.Server = httptest.NewServer(q)
	return q
}

// QueueURL is the address the real service would hand back from GetQueueUrl.
func (q *Queue) QueueURL() string { return q.URL + "/123456789012/" + q.Name }

// Bodies lists the bodies of the messages still in the queue.
func (q *Queue) Bodies() []string {
	q.mu.Lock()
	defer q.mu.Unlock()
	var out []string
	for _, m := range q.messages {
		if !m.deleted {
			out = append(out, m.body)
		}
	}
	return out
}

// Requests lists every call the stand-in has been sent, oldest first.
func (q *Queue) Requests() []Request {
	q.mu.Lock()
	defer q.mu.Unlock()
	return append([]Request(nil), q.requests...)
}

func md5hex(s string) string {
	sum := md5.Sum([]byte(s))
	return hex.EncodeToString(sum[:])
}

func (q *Queue) fail(w http.ResponseWriter, code, text string) {
	w.Header().Set("Content-Type", "application/x-amz-json-1.0")
	w.Header().Set("X-Amzn-Requestid", "req-0001")
	w.WriteHeader(http.StatusBadRequest)
	json.NewEncoder(w).Encode(map[string]string{"__type": "com.amazonaws.sqs#" + code, "message": text})
}

func (q *Queue) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	target := r.Header.Get("X-Amz-Target")
	var in struct {
		QueueName, QueueUrl, MessageBody, ReceiptHandle string
	}
	json.NewDecoder(r.Body).Decode(&in)

	q.mu.Lock()
	defer q.mu.Unlock()
	q.requests = append(q.requests, Request{target, r.Header.Get("Authorization")})

	if in.QueueUrl != "" && in.QueueUrl != q.QueueURL() {
		q.fail(w, "QueueDoesNotExist", "The specified queue does not exist.")
		return
	}

	reply := map[string]any{}
	switch strings.TrimPrefix(target, "AmazonSQS.") {
	case "GetQueueUrl":
		if in.QueueName != q.Name {
			q.fail(w, "QueueDoesNotExist", "The specified queue does not exist.")
			return
		}
		reply["QueueUrl"] = q.QueueURL()
	case "SendMessage":
		m := &message{id: fmt.Sprintf("msg-%04d", len(q.messages)+1), body: in.MessageBody}
		q.messages = append(q.messages, m)
		reply["MessageId"] = m.id
		reply["MD5OfMessageBody"] = md5hex(m.body)
	case "ReceiveMessage":
		var got []map[string]string
		for _, m := range q.messages {
			if !m.deleted {
				got = append(got, map[string]string{
					"MessageId": m.id, "ReceiptHandle": "handle-" + m.id, "Body": m.body, "MD5OfBody": md5hex(m.body),
				})
				break
			}
		}
		reply["Messages"] = got
	case "DeleteMessage":
		for _, m := range q.messages {
			if "handle-"+m.id == in.ReceiptHandle {
				m.deleted = true
			}
		}
	default:
		q.fail(w, "UnknownOperationException", "the stand-in does not know "+target)
		return
	}
	w.Header().Set("Content-Type", "application/x-amz-json-1.0")
	w.Header().Set("X-Amzn-Requestid", "req-0001")
	json.NewEncoder(w).Encode(reply)
}
