module github.com/ChristianFanell/link-checker/services/linkdata-service

go 1.25.3

require github.com/ChristianFanell/link-checker/pkg/models v0.0.0

require (
	github.com/likexian/whois v1.15.6 
	golang.org/x/net v0.35.0 
)

replace github.com/ChristianFanell/link-checker/pkg/models => ../../pkg/models
