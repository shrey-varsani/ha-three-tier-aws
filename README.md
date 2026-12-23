# Highly Available Three-Tier Web Application (`ha-three-tier-aws`)

[![CI Pipeline](https://github.com/shrey-varsani/ha-three-tier-aws/actions/workflows/ci.yml/badge.svg)](https://github.com/shrey-varsani/ha-three-tier-aws/actions/workflows/ci.yml)

A three-tier AWS architecture built with **Go (Gin)**, **PostgreSQL 16**, **React (Vite + TypeScript)**, **Nginx**, **Docker Compose**, and modular **Terraform**. All application endpoints, infrastructure modules, and static security scans were built and verified locally without incurring AWS costs.

For the detailed system specification and component breakdown, see [ARCHITECTURE.md](ARCHITECTURE.md).

---

## Architecture Overview

- **High Availability Layout:** 2 Availability Zones, 6 subnets total — 2 public (ALB & single NAT Gateway), 2 private app (EC2 Auto Scaling Group: min 2 / desired 2 / max 4), and 2 isolated private DB (Multi-AZ RDS PostgreSQL).
- **Network Security:** 3 chained security groups (`alb_sg` → `app_sg` → `db_sg`) plus VPC Flow Logs encrypted with a rotating KMS key.
- **Data & Storage:** Multi-AZ RDS PostgreSQL (`appdb`, engine `16`, `db.t3.micro`, KMS-encrypted, IAM DB auth & Performance Insights enabled, deletion protection on by default, RDS-managed Secrets Manager password by default), private KMS-encrypted S3 assets bucket with server access logging, and a least-privilege EC2 IAM Role + Instance Profile (no hardcoded AWS keys).
- **Application Tier:** Stateless Go (Gin) REST API (`/api/v1/items`, `/health`, `/health/live`, `/health/ready`) with bounded `pgxpool` connections, embedded SQL migrations, and non-root Alpine container (`golang:1.25-alpine` → `alpine:3.21`).
- **Presentation Tier:** React 19 + TypeScript SPA built with Vite and served by Nginx (`node:22-alpine` → `nginx:1.27-alpine`), proxying `/api/items` → `/api/v1/items`, `/api/`, and `/health/` to the API container.
- **Infrastructure as Code:** Modular Terraform (`infra/network`, `infra/data`, `infra/compute`) composed under a root `infra/` module (`terraform >= 1.5`, `hashicorp/aws ~> 5.0`, locked at `v5.100.0`).

```mermaid
flowchart TD
    Client["Client"] -->|"HTTP :80 (HTTPS :443 optional)"| ALB["Application Load Balancer<br/>(public subnets, alb_sg)"]

    subgraph VPC["VPC (10.0.0.0/16) across 2 AZs"]
        subgraph Public["Public Subnets (10.0.1.0/24, 10.0.2.0/24)"]
            ALB
            NAT["Single NAT Gateway + EIP"]
        end

        subgraph PrivateApp["Private App Subnets (10.0.10.0/24, 10.0.11.0/24)"]
            ASG["EC2 Auto Scaling Group<br/>(min 2, desired 2, max 4, app_sg)"]
        end

        subgraph IsolatedDB["Isolated DB Subnets (10.0.20.0/24, 10.0.21.0/24)"]
            RDS[("RDS PostgreSQL 16 Multi-AZ<br/>(db_name = appdb, db_sg)")]
        end
    end

    ALB -->|":8080 (/health/ready)"| ASG
    ASG -->|":5432"| RDS
    ASG -.->|"Outbound :443"| NAT
    ASG -.->|"IAM Instance Profile (KMS + S3)"| S3[("S3 Assets Bucket<br/>(public access blocked)")]
```

---

## Project Structure

```text
ha-three-tier-aws/
├── cmd/api/main.go             # Go API entrypoint, graceful shutdown, DB bootstrap
├── internal/                   # App packages (apperror, config, db, handler, middleware, model, repository, router, service)
├── migrations/                 # Embedded SQL migrations (001_create_items, 002_create_attachments, embed.go)
├── web/                        # React + Vite + TypeScript frontend & Nginx proxy config
├── infra/
│   ├── versions.tf             # Terraform & AWS provider constraints + root provider block
│   ├── variables.tf            # Root input variables (no hardcoded secrets)
│   ├── main.tf                 # Root module wiring ./network, ./data, and ./compute
│   ├── outputs.tf              # Exported VPC, subnet, SG, RDS, S3, IAM, ALB, and ASG outputs
│   ├── network/                # VPC, IGW, single NAT GW, 6 subnets, route tables, VPC Flow Logs, chained SGs
│   ├── data/                   # KMS key, Multi-AZ RDS PostgreSQL, S3 assets + access log buckets, IAM role/profile
│   └── compute/                # ALB, port 8080 target group (/health/ready), Launch Template (IMDSv2), ASG
├── Dockerfile                  # Multi-stage Go API container build (non-root)
├── docker-compose.yml          # Local 3-tier stack (postgres, api, web)
├── .env.example                # Environment variable template
├── Makefile                    # Build, test, fmt, vet, and smoke-check targets
├── ARCHITECTURE.md             # Detailed architecture specification
├── trivy-report.txt            # Saved Terraform IaC security scan report
└── trivy-image-report.txt      # Saved API container image security scan report
```

---

## Local Development

### Option 1: Docker Compose (Full 3-Tier Stack)

```bash
cp .env.example .env
docker compose up --build
```

| Service | Host URL | Health Check |
| :--- | :--- | :--- |
| `web` (React + Nginx) | `http://localhost:3000` | `http://localhost:3000/healthz` |
| `api` (Go / Gin) | `http://localhost:8080` | `http://localhost:8080/health/ready` |
| `postgres` (`postgres:16-alpine`) | `localhost:5432` | `pg_isready` |

### Option 2: Run Go API & Makefile Targets

```bash
make env            # Copy .env.example to .env if missing
make run            # Start API on :8080 (override with PORT=8081)
make test           # Run uncached unit tests
make test-coverage  # Run tests and print coverage summary
make check          # Run fmt, vet, test, and build
make health-ready   # Smoke check GET /health/ready
make api-list       # Smoke check GET /api/v1/items
```

### API Endpoints

| Method | Path | Purpose |
| :--- | :--- | :--- |
| `GET` | `/health` | Readiness check (server + DB pool) |
| `GET` | `/health/live` | Liveness check |
| `GET` | `/health/ready` | Readiness check (used by ALB target group & Docker healthcheck) |
| `POST` | `/api/v1/items` | Create an item |
| `GET` | `/api/v1/items` | List items |
| `GET` | `/api/v1/items/:id` | Get an item by ID |
| `PUT` | `/api/v1/items/:id` | Update an item |
| `DELETE` | `/api/v1/items/:id` | Delete an item |

The frontend Nginx config ([web/nginx.conf](web/nginx.conf)) also rewrites `/api/items*` to `/api/v1/items*`.

### Environment Variables

See [.env.example](.env.example) for the complete list. Key variables injected by `infra/compute` into `/etc/app/app.env` on EC2 instances include `APP_ENV`, `SERVER_PORT`, `INSTANCE_ID` (from IMDSv2), `DB_HOST`, `DB_PORT`, `DB_NAME`, `DB_USER`, `DB_SSLMODE=require`, `AUTO_MIGRATE=true`, and optional `DB_PASSWORD`, `DB_SECRET_ARN`, and `S3_BUCKET`.

---

## Infrastructure as Code (`infra/`)

### Module Summary

- **[infra/network/](infra/network/main.tf):** `10.0.0.0/16` VPC across 2 AZs, 6 subnets (2 public with `map_public_ip_on_launch = false`, 2 private app, 2 isolated DB), Internet Gateway, single NAT Gateway with EIP (cost-optimized), public/private/isolated route tables, KMS-encrypted VPC Flow Logs (30-day retention), and chained security groups (`alb_sg` → `app_sg` → `db_sg`).
- **[infra/data/](infra/data/main.tf):** Rotating customer-managed KMS key (`aws_kms_key.data`), Multi-AZ RDS PostgreSQL 16 (`db_name = "appdb"`, `db.t3.micro`, `gp3` encrypted, `publicly_accessible = false`, IAM DB auth, Performance Insights 7-day retention, `deletion_protection = true` by default, RDS-managed Secrets Manager password when `db_password` is `null`), private S3 assets bucket (public access blocked, `BucketOwnerEnforced`, versioning, `aws:kms` encryption with bucket key) with dedicated S3 access-logging bucket, and an EC2 IAM Role + Instance Profile with least-privilege S3 + KMS access.
- **[infra/compute/](infra/compute/main.tf):** Internet-facing ALB across public subnets (`alb_sg`, `drop_invalid_header_fields = true`), target group on port `8080` with `/health/ready` health check, optional TLS 1.3 HTTPS listener + HTTP→HTTPS `301` redirect via `certificate_arn`, Launch Template (latest Amazon Linux 2023 `x86_64` AMI, `t3.micro`, IMDSv2 enforced, encrypted `gp3` root volume, `user_data` writing `/etc/app/app.env`), and Auto Scaling Group (`min = 2`, `desired = 2`, `max = 4`) in private app subnets with rolling instance refresh.
- **[infra/main.tf](infra/main.tf):** Root composition wiring `module.network`, `module.data`, and `module.compute` together with zero hardcoded secrets.

### Offline Terraform Verification

Run from the repository root (no AWS credentials required):

```bash
terraform -chdir=infra fmt -check -recursive
terraform -chdir=infra init -backend=false
terraform -chdir=infra validate
```

### Dry Run & Deployment (AWS Credentials Required)

```bash
aws sts get-caller-identity
terraform -chdir=infra plan
terraform -chdir=infra apply
terraform -chdir=infra output
```

> Pass an explicit DB password only via environment variable (`TF_VAR_db_password`) or `-var` — never commit secrets. Leaving `db_password` unset lets RDS generate and rotate the password in AWS Secrets Manager (`db_master_user_secret_arn` output).
>
> The NAT Gateway, Elastic IP, ALB, EC2 instances, and Multi-AZ RDS instance incur hourly AWS costs once applied; run `terraform -chdir=infra destroy` (with `db_deletion_protection = false`) to tear down test environments.

---

## Security Scan Results

### Terraform IaC (`trivy-report.txt`)

Scanned with `trivy config` — **0 misconfigurations** across `.`, `compute/main.tf`, and `network/main.tf` (saved in [trivy-report.txt](trivy-report.txt)).

To re-run:

```bash
trivy config infra -o trivy-report.txt
```

Five rule IDs are explicitly suppressed inline with documented justifications:
- `AWS-0053` (`infra/compute/main.tf`) — Internet-facing ALB is intentional as the public ingress tier.
- `AWS-0054` (`infra/compute/main.tf`) — Fallback HTTP forwarding when `certificate_arn` is unset; setting `certificate_arn` enables TLS 1.3 on port `443` and `301` redirect from port `80`.
- `AWS-0104` (`infra/network/main.tf`) — Outbound HTTPS (`443`) from private app instances via NAT Gateway is required for AWS APIs, OS updates, and container registries (plaintext HTTP `80` egress was removed).
- `AWS-0089` / `AWS-0132` (`infra/data/main.tf`) — Applied only to the S3 server access-logging destination bucket (cannot log to itself, and AWS requires SSE-S3 rather than SSE-KMS for log delivery targets).

### API Container Image (`trivy-image-report.txt`)

Saved in [trivy-image-report.txt](trivy-image-report.txt) from scanning `ha-three-tier-aws-api` (`alpine:3.21.10` + compiled Go binary `/app/api`):
- **`alpine 3.21.10`:** 4 vulnerabilities (0 CRITICAL, 3 HIGH, 1 MEDIUM — `busybox` / `busybox-binsh` / `ssl_client` / `zlib`)
- **`app/api` (`gobinary`):** 56 vulnerabilities (0 CRITICAL, 26 HIGH, 27 MEDIUM, 2 LOW, 1 UNKNOWN)

These baseline findings are tracked for follow-up dependency upgrades (updating Go modules and rebuilding on a patched Alpine base image).

---

## Verification & Metrics

### CI/CD Automation

GitHub Actions ([.github/workflows/ci.yml](.github/workflows/ci.yml)) automatically runs three parallel jobs on every push and pull request to `main` (passing in ~40s):
- **Go API:** Sets up Go `1.25.0`, builds `./cmd/api`, and runs `go test ./...`.
- **Terraform Check:** Sets up Terraform `1.9.0`, checks formatting (`fmt -check -recursive`), initializes with `-backend=false`, and validates `infra/`.
- **Trivy IaC Scan:** Runs `aquasecurity/trivy-action@master` against `./infra`, failing on `HIGH` and `CRITICAL` misconfigurations.

---

## Known Notes & Next Steps

- **`.gitignore`:** Add `.terraform/` to [`.gitignore`](.gitignore) before committing so downloaded provider binaries are not staged.
- **Provider lock files:** Child/root `.terraform.lock.hcl` files initialized via a local `-plugin-dir` contain only `windows_amd64` checksums; run `terraform -chdir=infra init -backend=false -upgrade` (or `terraform providers lock`) when preparing multi-platform commits.
- **HTTPS on ALB:** When supplying `certificate_arn`, also add an inbound TCP `443` rule to `alb_sg` in [infra/network/main.tf](infra/network/main.tf).
- **Instance IAM extensions:** Attach `secretsmanager:GetSecretValue`, ECR pull, or `AmazonSSMManagedInstanceCore` policies to the EC2 role in [infra/data/main.tf](infra/data/main.tf) if instances fetch `DB_SECRET_ARN`, pull private images, or use SSM Session Manager.
- **NAT Gateway HA tradeoff:** A single NAT Gateway keeps costs low but introduces a single-AZ failure domain for outbound internet traffic from the second private app subnet.
