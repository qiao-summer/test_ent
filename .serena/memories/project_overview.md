# Project Overview

This is a Go project using the `ent` entity framework.
The project currently focuses on defining schemas for roles, menus, and their relationships.

## Tech Stack
- **Language**: Go 1.24.2
- **ORM/Framework**: ent (entgo.io/ent v0.14.5)

## Directory Structure
- `ent/`: Contains the ent code.
    - `schema/`: Entity definitions (`role.go`, `menu.go`, `role_menu.go`).
    - `generate.go`: Go generate directive for ent.
- `xuqiu.md`: Requirements documentation.
