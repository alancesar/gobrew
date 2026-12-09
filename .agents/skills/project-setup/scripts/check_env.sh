#!/bin/sh
# Read-only environment check for the gobrew repository.
# Prints [OK], [WARN], or [MISSING] for each prerequisite, third-party skill
# state, Docker daemon, and local service ports. Always exits 0.

set -u

ok() { printf '[OK]      %s\n' "$1"; }
warn() { printf '[WARN]    %s\n' "$1"; }
missing() { printf '[MISSING] %s\n' "$1"; }

check_go() {
	if ! command -v go >/dev/null 2>&1; then
		missing "go (required: 1.27+)"
		return
	fi

	ver=$(go version | awk '{print $3}')
	clean=${ver#go}
	major=${clean%%.*}
	rest=${clean#*.}
	minor=${rest%%.*}

	if [ "$major" -gt 1 ] 2>/dev/null || { [ "$major" -eq 1 ] && [ "$minor" -ge 27 ]; } 2>/dev/null; then
		ok "go ($ver)"
	else
		warn "go ($ver — requires go1.27+)"
	fi
}

check_golangci_lint() {
	if ! command -v golangci-lint >/dev/null 2>&1; then
		missing "golangci-lint v2 (required for make lint)"
		return
	fi

	raw=$(golangci-lint --version 2>&1 | head -n 1)
	case "$raw" in
		*"version 2."* | *"v2."*)
			ok "golangci-lint ($raw)"
			;;
		*)
			warn "golangci-lint ($raw — .golangci.yml requires v2)"
			;;
	esac
}

check_cmd() {
	name=$1
	note=$2
	if command -v "$name" >/dev/null 2>&1; then
		ok "$name ($(command -v "$name"))"
	else
		if [ "$note" = "optional" ]; then
			warn "$name (optional — not installed)"
		else
			missing "$name ($note)"
		fi
	fi
}

check_docker() {
	if ! command -v docker >/dev/null 2>&1; then
		missing "docker (required for make db-up / make test-integration)"
		return
	fi

	if docker info >/dev/null 2>&1; then
		ok "docker daemon running"
	else
		warn "docker installed, but daemon is not running"
	fi

	if docker compose version >/dev/null 2>&1; then
		ok "docker compose ($(docker compose version --short 2>/dev/null || printf 'available'))"
	else
		missing "docker compose plugin"
	fi
}

check_skills() {
	if [ ! -f skills-lock.json ]; then
		warn "skills-lock.json not found (run from repository root)"
		return
	fi

	pinned=$(grep -c '"skillPath":' skills-lock.json 2>/dev/null || printf '0')
	installed_agents=0
	installed_claude=0

	for name in $(sed -n 's/.*"skillPath":[[:space:]]*"skills\/\([^/]*\)\/SKILL.md".*/\1/p' skills-lock.json); do
		if [ -f ".agents/skills/$name/SKILL.md" ]; then
			installed_agents=$((installed_agents + 1))
		fi
		if [ -e ".claude/skills/$name/SKILL.md" ]; then
			installed_claude=$((installed_claude + 1))
		fi
	done

	if [ "$installed_agents" -eq "$pinned" ] && [ "$installed_claude" -eq "$pinned" ]; then
		ok "third-party skills ($installed_agents/$pinned in .agents/skills, $installed_claude/$pinned in .claude/skills)"
	else
		warn "third-party skills ($installed_agents/$pinned in .agents/skills, $installed_claude/$pinned in .claude/skills — run: make skills)"
	fi
}

check_port() {
	port=$1
	label=$2

	if command -v lsof >/dev/null 2>&1; then
		if lsof -nP -iTCP:"$port" -sTCP:LISTEN >/dev/null 2>&1; then
			warn "port $port ($label) is already in use"
		else
			ok "port $port ($label) is free"
		fi
	elif command -v ss >/dev/null 2>&1; then
		if ss -tln 2>/dev/null | grep -q ":$port "; then
			warn "port $port ($label) is already in use"
		else
			ok "port $port ($label) is free"
		fi
	else
		warn "port $port ($label) not checked (neither lsof nor ss available)"
	fi
}

printf '=== gobrew environment audit ===\n'
if [ ! -f go.mod ]; then
	warn "go.mod not found in $(pwd) — run this script from the repository root"
fi

check_go
check_golangci_lint
check_cmd make "required for Makefile targets"
check_cmd node "required for make skills"
check_cmd npx "required for make skills"
check_docker
check_cmd uv "optional"
check_cmd curl "optional"
check_cmd gh "optional"
check_skills
check_port 5432 "PostgreSQL"
check_port 9000 "RustFS S3 API"
check_port 9001 "RustFS Console"
