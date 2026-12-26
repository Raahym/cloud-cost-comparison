# Contributing to Cloud Cost Comparison

Thank you for considering contributing to Cloud Cost Comparison! This tool compares 36-month cloud costs across AWS, GCP, and Azure with volume discounts.

## Getting Started

1. Fork the repository
2. Clone your fork: `git clone https://github.com/your-username/cloud-cost-comparison.git`
3. Create a branch: `git checkout -b feature/your-feature-name`
4. Make your changes
5. Run tests: `go test ./...`
6. Run vet: `go vet ./...`
7. Run gofmt: `gofmt -l .` (should return no output)
8. Commit with a descriptive message
9. Push to your fork: `git push origin feature/your-feature-name`
10. Open a pull request

## Development Guidelines

- Write tests for all new functionality, especially for `CalculateMonthlyCost`, `CompareProviders`, and `SavingsAnalysis`
- Test edge cases: zero usage, no discounts, single provider, empty results
- Follow Go best practices and idioms
- Keep functions small and focused
- Add comments for exported types and functions
- Update the README if you change CLI flags, providers, or cost models
- All commits must include DCO sign-off (`Signed-off-by`)

## Adding a New Provider

1. Add the provider's cost model in `cmd/compare/main.go` with illustrative rates
2. Add volume discount tiers based on public pricing
3. Update the README with the new provider
4. Add test cases in `pkg/comparison/comparison_test.go`

## Submitting a Pull Request

- Ensure CI passes on your branch
- Reference any related issues in the PR description
- Keep PRs focused on a single concern
- Be responsive to review feedback

## Code of Conduct

This project follows the CNCF Code of Conduct. Be respectful and inclusive in all interactions.

## License

By contributing, you agree that your contributions will be licensed under the MIT License.
