package analysis

import (
	"context"
	"fmt"
	"net"
	"sync"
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
	var wg sync.WaitGroup
	var mu sync.Mutex // Mutex para proteger o acesso concorrente ao 'result'
	result := &DNSResult{}

	// Registros A (IPv4)
	wg.Add(1)
	go func() {
		defer wg.Done()
		ips, err := net.LookupIP(target)
		if err == nil {
			mu.Lock()
			for _, ip := range ips {
				if ipv4 := ip.To4(); ipv4 != nil {
					result.A = append(result.A, ipv4.String())
				}
			}
			mu.Unlock()
		}
	}()

	// Registros AAAA (IPv6)
	wg.Add(1)
	go func() {
		defer wg.Done()
		ips, err := net.LookupIP(target)
		if err == nil {
			mu.Lock()
			for _, ip := range ips {
				if ipv6 := ip.To16(); ipv6 != nil && ip.To4() == nil {
					result.AAAA = append(result.AAAA, ipv6.String())
				}
			}
			mu.Unlock()
		}
	}()

	// Registros MX (Mail Exchange)
	wg.Add(1)
	go func() {
		defer wg.Done()
		mxs, err := net.LookupMX(target)
		if err == nil {
			mu.Lock()
			for _, mx := range mxs {
				result.MX = append(result.MX, fmt.Sprintf("%d %s", mx.Pref, mx.Host))
			}
			mu.Unlock()
		}
	}()

	// Registros TXT (Text)
	wg.Add(1)
	go func() {
		defer wg.Done()
		txts, err := net.LookupTXT(target)
		if err == nil {
			mu.Lock()
			result.TXT = txts
			mu.Unlock()
		}
	}()

	// Registros NS (Name Server)
	wg.Add(1)
	go func() {
		defer wg.Done()
		nss, err := net.LookupNS(target)
		if err == nil {
			mu.Lock()
			for _, ns := range nss {
				result.NS = append(result.NS, ns.Host)
			}
			mu.Unlock()
		}
	}()

	// Espera todas as goroutines terminarem
	wg.Wait()

	return result
}

func performSSLCheck(target string) *SSLResult {
	time.Sleep(200 * time.Millisecond)

	now := time.Now().UTC()
	return &SSLResult{
		IsValid:        true,
		IssuedTo:       "example.com",
		IssuedBy:       "Let's Encrypt",
		ValidFrom:      now.AddDate(0, -2, 0),
		ValidUntil:     now.AddDate(0, 1, 0),
		DaysRemaining:  30,
		CoveredDomains: []string{"example.com", "subdomain.example.com"},
	}
}
