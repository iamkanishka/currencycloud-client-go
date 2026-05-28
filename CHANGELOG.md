# Changelog

## v1.0.0 — Initial Release

### Added

#### Core SDK
- Initial release of the Currencycloud Go SDK
- Full Currencycloud v2 API client support
- Strongly typed request and response models
- Centralized API client facade
- Goroutine-safe client architecture

#### Authentication & Session Management
- Automatic authentication handling
- Lazy session initialization
- Session reuse and lifecycle management
- Automatic logout support

#### Infrastructure
- Configurable HTTP transport layer
- Connection pooling support
- Configurable request timeouts
- Configurable connection timeouts
- Retry middleware with exponential backoff
- Configurable retry policies

#### Environment Support
- Demo environment support
- Production environment support
- Custom base URL overrides

#### Service Modules
- Accounts API
- Balances API
- Beneficiaries API
- Contacts API
- Conversions API
- Funding API
- Payments API
- Payers API
- Rates API
- Reference API
- Reporting API
- Transactions API
- Transfers API
- Withdrawals API

#### Account Scoping
- `OnBehalfOf` sub-account support
- Scoped client request handling

#### Webhooks
- Webhook signature verification
- Webhook payload parsing utilities
- Signature generation helpers

#### Error Handling
- Typed API errors
- Authentication errors
- Validation errors
- Network errors
- Rate limit errors
- Retryable error detection helpers

#### Developer Experience
- Repository-based interfaces
- Dependency injection support
- Mock-friendly architecture
- DDD-inspired layered architecture
- Shared public SDK facade

#### Performance
- HTTP keep-alive support
- Idle connection reuse
- Reduced authentication overhead
- Centralized retry orchestration

#### Testing
- Interface-driven services
- Testable repositories
- Mock service compatibility

#### Documentation
- Full README documentation
- Usage examples
- Configuration examples
- Error handling examples
- Webhook verification examples

---

## Planned

### Upcoming Features
- OpenTelemetry integration
- Circuit breaker middleware
- Request tracing hooks
- Streaming webhook listener
- Rate limit telemetry
- Sandbox testing fixtures
- Middleware extensibility
- Enhanced observability tooling
