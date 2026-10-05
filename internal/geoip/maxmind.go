package geoip

import (
	"errors"
	"fmt"
	"net"

	"github.com/oschwald/geoip2-golang"
)

// maxMindResolver resolves IP addresses using MaxMind GeoIP2 / GeoLite2 database files.
type maxMindResolver struct {
	cityReader *geoip2.Reader
	asnReader  *geoip2.Reader
	ispReader  *geoip2.Reader
	language   string
	closers    []func() error
}

// MaxMindOption configures maxMindResolver.
type MaxMindOption func(*maxMindResolver) error

// WithCityFile loads a GeoIP2 / GeoLite2 City .mmdb file.
func WithCityFile(filePath string) MaxMindOption {
	return func(r *maxMindResolver) error {
		if filePath == "" {
			return nil
		}
		reader, err := geoip2.Open(filePath)
		if err != nil {
			return fmt.Errorf("failed to open GeoIP City database at %q: %w", filePath, err)
		}
		r.cityReader = reader
		r.closers = append(r.closers, reader.Close)
		return nil
	}
}

// WithASNFile loads a GeoIP2 / GeoLite2 ASN .mmdb file.
func WithASNFile(filePath string) MaxMindOption {
	return func(r *maxMindResolver) error {
		if filePath == "" {
			return nil
		}
		reader, err := geoip2.Open(filePath)
		if err != nil {
			return fmt.Errorf("failed to open GeoIP ASN database at %q: %w", filePath, err)
		}
		r.asnReader = reader
		r.closers = append(r.closers, reader.Close)
		return nil
	}
}

// WithISPFile loads a GeoIP2 ISP .mmdb file.
func WithISPFile(filePath string) MaxMindOption {
	return func(r *maxMindResolver) error {
		if filePath == "" {
			return nil
		}
		reader, err := geoip2.Open(filePath)
		if err != nil {
			return fmt.Errorf("failed to open GeoIP ISP database at %q: %w", filePath, err)
		}
		r.ispReader = reader
		r.closers = append(r.closers, reader.Close)
		return nil
	}
}

// NewMaxMindResolver creates a new MaxMind GeoIP resolver.
func NewMaxMindResolver(opts ...MaxMindOption) (Resolver, error) {
	r := &maxMindResolver{
		language: "en",
	}
	for _, opt := range opts {
		if err := opt(r); err != nil {
			_ = r.Close()
			return nil, err
		}
	}
	return r, nil
}

// Lookup resolves country code, city name and mobile operator/ISP for the given IP address string.
func (r *maxMindResolver) Lookup(ip net.IP) Result {
	var country, city, mobileOperator string

	if r.cityReader != nil {
		if record, err := r.cityReader.City(ip); err == nil && record != nil {
			country = record.Country.IsoCode
			if country == "" {
				country = record.RegisteredCountry.IsoCode
			}

			if r.language != "" && record.City.Names != nil {
				city = record.City.Names[r.language]
			}
		}
	}

	if r.ispReader != nil {
		if record, err := r.ispReader.ISP(ip); err == nil && record != nil {
			mobileOperator = record.ISP
			if mobileOperator == "" {
				mobileOperator = record.Organization
			}
			if mobileOperator == "" {
				mobileOperator = record.AutonomousSystemOrganization
			}
		}
	}

	if mobileOperator == "" && r.asnReader != nil {
		if record, err := r.asnReader.ASN(ip); err == nil && record != nil {
			mobileOperator = record.AutonomousSystemOrganization
		}
	}

	return Result{
		Country: country,
		City:    city,
		ISP:     mobileOperator,
	}
}

// Close closes any underlying open GeoIP database readers.
func (r *maxMindResolver) Close() error {
	var errs []error
	for _, closer := range r.closers {
		if err := closer(); err != nil {
			errs = append(errs, err)
		}
	}
	return errors.Join(errs...)
}
