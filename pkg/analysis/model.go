package analysis

import (
	"time"
	"github.com/google/uuid"
)

type AnalysisResult struct {
	ID        uuid.UUID          `bson:"_id" json:"id"`
	Target    string             `bson:"target"`
	Status    string             `bson:"status"`
	CheckedAt time.Time          `bson:"checked_at"`
	DNS       *DNSResult         `bson:"dns,omitempty" json:"dns,omitempty"`
	SSL       *SSLResult         `bson:"ssl,omitempty" json:"ssl,omitempty"`
	Headers   *HeaderResult      `bson:"headers,omitempty" json:"headers,omitempty"`
}

type HeaderResult struct {
	StatusCode  int                    `bson:"status_code" json:"status_code"`
	Headers     map[string][]string    `bson:"headers" json:"headers"`
	Error       string                 `bson:"error,omitempty" json:"error,omitempty"`    
}

type DNSResult struct {
		A     []string `bson:"a,omitempty" json:"a,omitempty"`
		AAAA  []string `bson:"aaaa,omitempty" json:"aaaa,omitempty"`
		CNAME []string `bson:"cname,omitempty" json:"cname,omitempty"`
		MX    []string `bson:"mx,omitempty" json:"mx,omitempty"`
		NS    []string `bson:"ns,omitempty" json:"ns,omitempty"`
		TXT   []string `bson:"txt,omitempty" json:"txt,omitempty"`
		Error string   `bson:"error,omitempty" json:"error,omitempty"`
}

type SSLResult struct {
		IsValid         bool      `bson:"is_valid" json:"is_valid"`
		IssuedTo        string    `bson:"issued_to" json:"issued_to"`
		IssuedBy        string    `bson:"issued_by" json:"issued_by"`
		ValidFrom       time.Time `bson:"valid_from" json:"valid_from"`
		ValidUntil      time.Time `bson:"valid_until" json:"valid_until"`
		DaysRemaining   int       `bson:"days_remaining" json:"days_remaining"`
		CoveredDomains  []string  `bson:"covered_domains" json:"covered_domains"`
		Error           string    `bson:"error" json:"error"`
}