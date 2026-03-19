module github.com/ArmandoHerra/firecrawl-go-sdk-demo

go 1.23

// Use the local fork during development:
replace github.com/firewcrawl/firecrawl-go/v2 => ../firecrawl-go

require (
	github.com/firewcrawl/firecrawl-go/v2 v2.0.0-00010101000000-000000000000 // indirect
	github.com/google/uuid v1.6.0 // indirect
)
