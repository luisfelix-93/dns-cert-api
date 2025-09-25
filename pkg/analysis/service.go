package analysis
import (
	"context"
	"time"
)

type service struct {
	repo Repository
}

func NewService(repo Repository) Service {
	return &service{
		repo: repo,
	}
}


func (s *service) GetHistory(ctx context.Context, target string) ([]*AnalysisResult, error) {
	return s.repo.FindByTarget(ctx, target)
}

func (s *service) Analyze(ctx context.Context, target string) (*AnalysisResult, error) {
	dnsChan := make(chan *DNSResult)
	sslChan := make(chan *SSLResult)
	
	go func() {
		dnsChan <- performDNSCheck(target)
	}()

	go func() {
		sslChan <- performSSLCheck(target)
	}()

	var dnsResult *DNSResult
	var sslResult *SSLResult
	for i := 0; i < 2; i++ {
		select {
			case dnsResult = <-dnsChan:
			case sslResult = <-sslChan:
		}
	}

	result := &AnalysisResult{
		Target:    target,
		Status:    "success",
		CheckedAt: time.Now(),
		DNS:       dnsResult,
		SSL:       sslResult,
	}

	if err := s.repo.Create(ctx, result); err != nil {
		return result, err
	}

	return result, nil
}

func performDNSCheck(target string) *DNSResult {
	time.Sleep(150 * time.Millisecond)

	return &DNSResult{
		A:     []string{"192.168.0.1"},
		AAAA:  []string{"2001:db8::1"},
		CNAME: []string{"example.com"},
		MX:    []string{"mail.example.com"},
		NS:    []string{"ns1.example.com", "ns2.example.com"},
		TXT:   []string{"txt1", "txt2"},
	}
}

func performSSLCheck(target string) *SSLResult {
	time.Sleep(200 * time.Millisecond)

	now := time.Now().UTC()
	return &SSLResult{
		IsValid:         true,
		IssuedTo:        "example.com",
		IssuedBy:        "Let's Encrypt",
		ValidFrom:       now.AddDate(0, -2, 0),
		ValidUntil:      now.AddDate(0, 1, 0),
		DaysRemaining:   30,
		CoveredDomains:  []string{"example.com", "subdomain.example.com"},
	}
}