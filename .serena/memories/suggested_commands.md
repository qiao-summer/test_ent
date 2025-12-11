# Suggested Commands

## Code Generation
To regenerate the ent assets after modifying schemas:
```bash
go generate ./ent
```
Or manually:
```bash
go run -mod=mod entgo.io/ent/cmd/ent generate ./ent/schema
```

## Testing
(Standard Go testing)
```bash
go test ./...
```
