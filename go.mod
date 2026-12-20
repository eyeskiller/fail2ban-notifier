module github.com/eyeskiller/fail2ban-notifier

go 1.26.0

toolchain go1.26.12

// Development and testing dependencies would go here if needed:
// github.com/stretchr/testify v1.8.4 // for enhanced testing
// github.com/golang/mock v1.6.0 // for mocking in tests

require (
	github.com/maxmind/mmdbwriter v1.2.0
	github.com/oschwald/maxminddb-golang/v2 v2.10.0
	golang.org/x/term v0.49.0
)

require (
	go4.org/netipx v0.0.0-20231129151722-fdeea329fbba // indirect
	golang.org/x/sys v0.51.0 // indirect
)
