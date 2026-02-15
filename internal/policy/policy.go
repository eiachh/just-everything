// Package policy handles request filtering/enforcement, broken into separate files
// by responsibility for maintainability (mirroring proxy pkg structure):
//   - block.go: block list, CheckBlock, HandleBlock
//   - redirect.go: redirect map, CheckRedirect, HandleRedirect
//
// Shared data (lists/maps) is file-scoped; funcs are called from proxy handlers.
// Extensible for dynamic policies (e.g., YAML load in config pkg) or more rules.
// This ensures single responsibility: proxy focuses on forwarding/tunneling.
package policy
