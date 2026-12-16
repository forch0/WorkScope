# WorkScope
## Organisational Operations Intelligence Platform

**Product Specification & Engineering Blueprint**

| Property | Value |
|---|---|
| Product | WorkScope |
| Version | 2.0 |
| Status | Implementation specification |
| Category | Enterprise Software / Data Intelligence |
| Architecture | Modular backend with independently deployable ingestion workers |
| Primary Backend | Go |
| Frontend | React + TypeScript |
| Database | PostgreSQL |
| AI | LLM-powered analytical assistant |
| Deployment | Docker |
| Licence | Apache-2.0 (proposed) |

---

# 1. Executive Summary

## 1.1 Product Definition

WorkScope is an organisational operations intelligence platform that connects fragmented business systems, transforms their data into a consistent organisational model, and provides actionable insights into how an organisation operates.

Modern distributed organisations depend on multiple software systems to manage engineering activities, projects, workforce information, internal support, and operational processes.

These systems generate substantial amounts of data, but that information is frequently disconnected.

Management teams consequently struggle to answer questions that require information from multiple systems.

Examples include:

- Which operational processes are becoming less efficient?
- Where are internal workloads increasing?
- Which departments are experiencing recurring bottlenecks?
- How are organisational structures changing?
- What patterns explain changes in operational performance?
- Which processes would benefit from intervention?

WorkScope addresses this problem by creating a unified intelligence layer across existing organisational systems.

It is not intended to replace HR, project management, support, or engineering platforms.

Instead, it connects them.

## 1.2 Product Vision

Enable organisations to understand how their operations function by transforming fragmented business data into reliable, accessible, and actionable intelligence.

## 1.3 Product Proposition

**Connect your organisation. Understand how it works. Improve how it operates.**

WorkScope provides four interconnected capabilities:

1. Connect: Integrate data from existing business systems.
2. Understand: Normalise and relate information across systems.
3. Analyse: Identify operational patterns, trends, and bottlenecks.
4. Act: Make evidence-based decisions and initiate approved workflows.

---

# 2. The Problem

## 2.1 Fragmented Organisational Data

A distributed technology company might use:

| Function | Existing systems |
|---|---|
| Engineering | GitHub, GitLab |
| Project delivery | Jira |
| People operations | HR platforms |
| Internal support | Service desk software |
| Communication | Slack |
| Scheduling | Google Calendar |
| Business reporting | Spreadsheets and BI platforms |

Each system has its own data model, identifiers, API conventions, authentication mechanisms, and reporting capabilities.

Understanding organisational performance across these systems requires considerable manual effort.

## 2.2 Operational Blind Spots

Existing platforms are generally optimised for their individual functions.

GitHub reports engineering activity.

Jira reports work-item status.

HR systems maintain organisational records.

Support platforms report request activity.

However, management often needs answers that cross these boundaries.

For example:

A department experiences increasing delivery delays.

Understanding the problem may require examining:
- Changes in work-item volume.
- Work-item age and resolution patterns.
- Changes in team composition.
- Internal support demand.
- Historical operational trends.

WorkScope aims to make this cross-system analysis possible.

## 2.3 Manual Reporting

Organisations frequently export information from several applications and reconcile it manually.

This creates:
- Repeated administrative work.
- Inconsistent reporting.
- Delayed insights.
- Difficult-to-reproduce calculations.
- Limited historical comparisons.

## 2.4 Limited Analytical Accessibility

Business intelligence tools can be powerful but frequently require technical knowledge.

Managers should be able to ask questions about their organisation without having to understand database schemas or write SQL.

## 2.5 Uncontrolled AI Adoption

LLMs make organisational analysis more accessible, but generic AI assistants cannot be trusted with unrestricted access to sensitive business information.

Organisations need controlled analytical tools that:
- Respect permissions.
- Execute validated queries.
- Return traceable results.
- Distinguish evidence from interpretation.
- Maintain audit records.

---

# 3. Product Objectives

## 3.1 Primary Objectives

1. Connect multiple organisational data sources through reusable integration services.
2. Establish a consistent data model across disconnected systems.
3. Provide reliable ingestion, validation, and synchronisation.
4. Analyse operational performance across different organisational domains.
5. Deliver interactive and accessible analytical dashboards.
6. Enable natural-language exploration of authorised organisational data.
7. Maintain strong security, privacy, and data governance.
8. Provide observable and maintainable backend services.

## 3.2 What WorkScope Is Not

WorkScope is not:

- An HR management system.
- A payroll application.
- A recruitment platform.
- An employee surveillance tool.
- An employee productivity scoring system.
- A replacement for Jira, GitHub, or existing operational software.
- A generic chatbot.
- A general-purpose business intelligence replacement.

Its purpose is to provide an intelligence layer that makes existing organisational information more useful.

---

# 4. Target Users

## 4.1 Executives and Leadership

Need an organisation-wide understanding of operational performance.

Capabilities:
- Organisation-wide analytics.
- Departmental comparisons.
- Operational trends.
- Historical performance.
- Evidence-backed AI insights.

## 4.2 Department Managers

Need visibility into the processes and activities within their departments.

Capabilities:
- Departmental dashboards.
- Workload trends.
- Delivery analytics.
- Operational bottlenecks.
- Historical comparisons.

## 4.3 Operations Managers

Need to monitor internal processes and identify inefficiencies.

Capabilities:
- Internal request analytics.
- Resolution-time monitoring.
- Process performance.
- Workload distribution.
- Operational reporting.

## 4.4 People Operations Analysts

Need an understanding of workforce composition and organisational changes.

Capabilities:
- Workforce distribution.
- Headcount trends.
- Departmental structure.
- Organisational changes.

## 4.5 System Administrators

Need to manage integrations, permissions, and platform reliability.

Capabilities:
- Data source management.
- Connector configuration.
- Synchronisation monitoring.
- User and role management.
- Audit logs.

---

# 5. Product Architecture: Four Core Capabilities

## 5.1 Connect — Data Integration

Collect information from existing business systems.

Initial sources:

| Source | Information collected | Priority |
|---|---|---|
| CSV/Excel | Workforce and operational records | P0 |
| GitHub | Repositories, issues, pull requests and events | P0 |
| Jira | Projects, work items and status history | P1 |
| Google Calendar | Aggregated scheduling information | P2 |
| GitLab | Projects, issues and merge requests | P2 |

P0 denotes MVP requirements; P1 and P2 are subsequent extensions.

Each integration must implement a common connector interface.

### Connector Responsibilities

- Authentication.
- Configuration validation.
- Data retrieval.
- Pagination.
- Incremental synchronisation.
- Rate-limit handling.
- Data transformation.
- Error reporting.
- Health monitoring.

### Connector Lifecycle

1. Registration.
2. Credential configuration.
3. Authentication.
4. Connection validation.
5. Initial synchronisation.
6. Incremental synchronisation.
7. Failure recovery.
8. Disconnection.

### Integration Requirements

- Support multiple instances of a provider.
- Securely store credentials.
- Track synchronisation cursors.
- Support idempotent ingestion.
- Prevent duplicate records.
- Implement exponential backoff.
- Respect external API limits.
- Record execution history.
- Support manual synchronisation.
- Expose connector health.

The core application must not depend directly on the implementation details of any individual external provider.

## 5.2 Understand — Unified Data Layer

Different platforms describe similar concepts differently.

For example:

- GitHub uses repositories and pull requests.
- Jira uses projects and issues.
- HR systems use departments and employees.

WorkScope introduces a consistent internal representation.

### Core Domains

**Organisation**
- Organisation.
- Department.
- Team.
- Member.

**Integration**
- Data source.
- Connector.
- External account.
- Synchronisation run.

**Engineering**
- Repository.
- Issue.
- Pull request.
- Review.
- Engineering event.

**Operations**
- Request.
- Request category.
- Request status.
- Resolution.
- Operational event.

**Analytics**
- Metric definition.
- Aggregation.
- Analytical result.
- Data lineage.

### Entity Resolution

A single person may appear in several connected systems.

For example:

- GitHub: `fortune-dev`
- Jira: `fortune.gabriel`
- HR: `EMP-001`

WorkScope must support controlled identity mapping between external records and internal organisational identities.

Matching should use verified identifiers where available.

Uncertain matches must be reviewed rather than automatically merged.

### Data Quality

The platform must identify:

- Missing required fields.
- Invalid timestamps.
- Unrecognised statuses.
- Duplicate records.
- Broken relationships.
- Unmapped external identities.
- Inconsistent source records.

Data quality issues must be visible to administrators.

### Data Lineage

Every analytical result should be traceable to:
- Source provider.
- External record identifier where applicable.
- Import or synchronisation run.
- Transformation rules.
- Calculation definition.
- Reporting period.

---

# 6. Analyse — Operational Intelligence

This is the core business value of WorkScope.

The platform should provide insights into how organisational processes operate.

The initial implementation should focus on three analytical domains.

## 6.1 Engineering Operations

Use GitHub data to understand engineering workflows at an aggregate level.

### Metrics

- Open issue volume.
- Issue resolution time.
- Pull request volume.
- Pull request review duration.
- Pull request merge duration.
- Repository activity trends.
- Outstanding work items.
- Age distribution of unresolved issues.

### Analytical Questions

- Are unresolved issues increasing?
- Which repositories have growing issue backlogs?
- How have pull request review times changed?
- Are review delays concentrated in particular repositories?
- How does issue resolution vary across projects?

### Important Constraints

Engineering activity metrics must not be treated as individual productivity scores.

The objective is to understand workflows, identify process bottlenecks, and improve engineering operations.

## 6.2 Project Delivery Analytics

Use Jira data to understand delivery processes.

### Metrics

- Open work items.
- Completed work items.
- Work-item age.
- Cycle time.
- Lead time.
- Work in progress.
- Blocked work items.
- Status transitions.
- Historical completion trends.

### Analytical Questions

- Where are work items spending the most time?
- Which workflow stages accumulate work?
- Are blocked items increasing?
- How have delivery times changed?
- Which projects have recurring delays?

### Metric Definitions

Cycle time:

Time between work starting and completion.

Lead time:

Time between work creation and completion.

Work in progress:

Number of items currently being worked on, according to the configured workflow definition.

Metric definitions must be configurable where organisations use different workflows.

## 6.3 Internal Operations Analytics

Use operational request records to understand how internal processes perform.

For the MVP, use synthetic support-request data imported through CSV.

### Metrics

- Total requests.
- Requests by category.
- Requests by department.
- Open requests.
- Average resolution time.
- Median resolution time.
- Request backlog.
- Resolution trends.
- Reopened requests.

### Analytical Questions

- Which categories generate the most requests?
- Are resolution times increasing?
- Which departments experience recurring operational delays?
- What proportion of requests remains unresolved?
- How does request volume change over time?

---

# 7. AI-Powered Intelligence Assistant

## 7.1 Purpose

Provide a natural-language interface to WorkScope's analytical capabilities.

The assistant should make organisational analytics accessible to non-technical users.

It must operate on top of the platform's structured analytical services.

It must not become a separate, unrestricted database interface.

## 7.2 Example Questions

- How has engineering issue resolution changed over the last quarter?
- Which repositories have the largest unresolved backlogs?
- What are the biggest operational bottlenecks?
- Compare delivery trends across departments.
- Why did average request resolution time increase?
- Summarise operational changes over the past month.

## 7.3 Processing Workflow

1. Receive the question.
2. Authenticate the user.
3. Determine the user's permitted analytical domains.
4. Identify the relevant metric definitions.
5. Select approved analytical tools.
6. Validate the requested filters and time range.
7. Execute queries through the analytics API.
8. Retrieve supporting results.
9. Generate a structured explanation.
10. Return figures, evidence and relevant visualisations.
11. Record the interaction according to retention policy.

## 7.4 Analytical Tool Interface

The LLM should have access to explicitly defined functions such as:

```text
get_issue_trends()
get_pull_request_metrics()
get_delivery_metrics()
get_operational_request_metrics()
compare_periods()
get_department_summary()
get_metric_definition()
```

Each function must:
- Validate its inputs.
- Enforce user permissions.
- Apply query limits.
- Return structured results.
- Include metric definitions.
- Identify the relevant reporting period.

## 7.5 Evidence-Based Responses

Every numerical statement must originate from actual analytical results.

Example:

**User:**

Why did average issue resolution time increase this quarter?

**WorkScope:**

The average issue resolution time increased from 4.2 days to 6.1 days compared with the previous quarter.

The largest increase occurred in Repository A.

Supporting observations:
- Open issue volume increased.
- A larger proportion of issues remained unresolved for more than seven days.
- The increase was concentrated in two issue categories.

**Possible interpretation:**

The increase may be associated with growing unresolved work and a concentration of older issues.

**Evidence:**

- Reporting period.
- Metric definition.
- Source records.
- Comparison results.
- Dashboard link.

The assistant must not claim to know the cause of a change unless the available data supports that conclusion.

## 7.6 AI Safety

- No unrestricted SQL generation and execution.
- No cross-organisation information access.
- No access beyond the user's permissions.
- No hidden personal-data extraction.
- No autonomous employment decisions.
- No unapproved external actions.
- No fabricated numerical results.
- Explicit human approval for consequential operations.

---

# 8. User Experience

## 8.1 Application Navigation

```text
WorkScope
│
├── Overview
│
├── Intelligence
│   ├── AI Analyst
│   └── Saved Reports
│
├── Engineering
│   ├── Overview
│   ├── Repositories
│   ├── Issues
│   └── Pull Requests
│
├── Delivery
│   ├── Overview
│   ├── Work Items
│   ├── Cycle Time
│   └── Workflow Analysis
│
├── Operations
│   ├── Overview
│   ├── Requests
│   └── Resolution Analytics
│
├── Integrations
│   ├── Connected Sources
│   ├── Available Connectors
│   └── Synchronisation History
│
└── Administration
    ├── Users and Roles
    ├── Organisation
    ├── Audit Logs
    └── Settings
```

Navigation should be permission-aware.

## 8.2 Overview Dashboard

The main dashboard should answer:

**How is the organisation operating?**

It should display:

- Engineering activity trends.
- Outstanding work items.
- Delivery cycle-time trends.
- Internal request volumes.
- Operational resolution times.
- Data source health.
- Recent organisational changes.

Every visualisation should have:
- A clearly defined metric.
- A reporting period.
- Appropriate units.
- Data freshness information.
- An explanation of its calculation.

## 8.3 Visualisation Requirements

- Interactive line charts.
- Bar charts.
- Distribution charts.
- Time-series comparisons.
- Filterable tables.
- Drill-down navigation.
- Date-range selection.
- Exportable reports.

Provide accessible text or tabular alternatives to visualisations.

---

# 9. Technical Architecture

## 9.1 Architectural Approach

WorkScope will use a modular architecture with clear domain boundaries.

The core API should initially be a modular Go application.

The ingestion worker should be independently executable and deployable.

Python should only be introduced where it provides a clear advantage for analytical or ML-specific workloads.

Avoid creating services simply to increase the number of technologies used.

## 9.2 High-Level Architecture

```text
                  EXTERNAL SYSTEMS

        ┌──────────┬──────────┬──────────┐
        │ GitHub   │   Jira   │   CSV    │
        └────┬─────┴────┬─────┴────┬─────┘
             │          │          │
             └──────────┼──────────┘
                        │
                CONNECTOR INTERFACE
                        │
                ┌───────▼────────┐
                │ Go Ingestion   │
                │ Worker         │
                └───────┬────────┘
                        │
                VALIDATION LAYER
                        │
                NORMALISATION
                        │
                ENTITY RESOLUTION
                        │
                  POSTGRESQL
                        │
              ┌─────────┴──────────┐
              │                    │
        ANALYTICS SERVICES    SYNC HISTORY
              │                    │
              └─────────┬──────────┘
                        │
                  GO APPLICATION API
                        │
             ┌──────────┴──────────┐
             │                     │
       REACT DASHBOARD       AI ANALYST
             │                     │
             └──────────┬──────────┘
                        │
                    USERS
```

## 9.3 Technology Stack

### Backend

- Go.
- REST APIs.
- PostgreSQL.
- Redis only when justified.
- OpenAPI specification.

### Frontend

- React.
- TypeScript.
- Tailwind CSS.
- Apache ECharts or Recharts.

### Data Processing

- Go for ingestion and core transformations.
- SQL for analytical queries and aggregations.
- Python for optional specialised analytical workloads.

### AI

- LLM API integration.
- Function/tool calling.
- Structured outputs.
- Retrieval where documentation search is needed.

### Infrastructure

- Docker.
- Docker Compose.
- GitHub Actions.
- Kubernetes as an optional later extension.

### Observability

- OpenTelemetry.
- Prometheus.
- Grafana.
- Structured logging.

---

# 10. Backend Engineering Design

## 10.1 Core Modules

```text
services/
└── api/
    └── internal/
        ├── auth/
        ├── organisation/
        ├── users/
        ├── integrations/
        ├── engineering/
        ├── delivery/
        ├── operations/
        ├── analytics/
        ├── intelligence/
        ├── audit/
        └── platform/
```

Each module should own its business rules and data-access boundaries.

## 10.2 Ingestion Worker

```text
services/
└── ingestion/
    └── internal/
        ├── connectors/
        │   ├── github/
        │   ├── jira/
        │   └── csv/
        ├── scheduler/
        ├── pipeline/
        ├── validation/
        ├── normalisation/
        ├── deduplication/
        ├── retry/
        └── monitoring/
```

## 10.3 Connector Contract

Define a common Go interface.

Illustrative contract:

```go
type Connector interface {
    Validate(ctx context.Context) error

    Fetch(
        ctx context.Context,
        cursor string,
    ) (FetchResult, error)

    HealthCheck(ctx context.Context) error
}
```

`FetchResult` should contain:
- Retrieved records.
- Next cursor.
- Whether additional pages exist.
- Relevant rate-limit information.

Provider-specific transformations should be isolated from the core domain.

## 10.4 Synchronisation Lifecycle

```text
SCHEDULED
    |
    v
RUNNING
    |
    v
FETCHING
    |
    v
VALIDATING
    |
    v
NORMALISING
    |
    v
PERSISTING
    |
    v
COMPLETED
```

Failure states should include:

```text
FAILED
RETRYING
CANCELLED
PARTIALLY_COMPLETED
```

Synchronisation must be safe to repeat.

A repeated request must not create duplicate records.

## 10.5 API Design

Base path:

```text
/api/v1
```

### Authentication

```http
POST /auth/login
POST /auth/logout
GET  /auth/me
```

### Integrations

```http
GET    /integrations
POST   /integrations
GET    /integrations/{id}
PATCH  /integrations/{id}
DELETE /integrations/{id}

POST /integrations/{id}/sync
GET  /integrations/{id}/sync-runs
GET  /integrations/{id}/health
```

### Engineering Analytics

```http
GET /engineering/overview
GET /engineering/issues
GET /engineering/issue-trends
GET /engineering/pull-requests
GET /engineering/review-metrics
```

### Delivery Analytics

```http
GET /delivery/overview
GET /delivery/work-items
GET /delivery/cycle-time
GET /delivery/lead-time
GET /delivery/work-in-progress
```

### Operations Analytics

```http
GET /operations/overview
GET /operations/requests
GET /operations/resolution-times
GET /operations/trends
```

### Intelligence

```http
POST /intelligence/query
GET  /intelligence/conversations
GET  /intelligence/conversations/{id}
```

### Administration

```http
GET  /admin/users
POST /admin/users
GET  /admin/roles
GET  /admin/audit-logs
```

All APIs must implement validation, authentication, authorisation, pagination, consistent errors and appropriate request limits.

---

# 11. Data Model

The following is the initial conceptual relational model.

## 11.1 Organisation

```text
organisations
- id
- name
- slug
- created_at
- updated_at
```

## 11.2 Departments

```text
departments
- id
- organisation_id
- name
- parent_department_id
- created_at
```

## 11.3 Users

```text
users
- id
- organisation_id
- email
- password_hash
- display_name
- status
- created_at
- updated_at
```

## 11.4 Teams

```text
teams
- id
- organisation_id
- department_id
- name
- created_at
```

## 11.5 Members

```text
members
- id
- organisation_id
- team_id
- display_name
- external_identity
- created_at
```

Member identity records should be separated from login credentials.

## 11.6 Data Sources

```text
data_sources
- id
- organisation_id
- provider
- name
- status
- configuration
- last_synced_at
- created_at
- updated_at
```

Secrets must not be stored as ordinary configuration values.

## 11.7 External Records

```text
external_records
- id
- organisation_id
- data_source_id
- external_id
- entity_type
- payload
- content_hash
- first_seen_at
- last_seen_at
- updated_at
```

Use a uniqueness constraint appropriate to the organisation, source and external record identity.

## 11.8 Engineering Records

```text
repositories
- id
- organisation_id
- data_source_id
- external_id
- name
- full_name
- default_branch
- created_at
```

```text
issues
- id
- repository_id
- external_id
- title
- state
- category
- created_at
- closed_at
- updated_at
```

```text
pull_requests
- id
- repository_id
- external_id
- state
- created_at
- merged_at
- closed_at
- updated_at
```

## 11.9 Delivery Records

```text
projects
- id
- organisation_id
- data_source_id
- external_id
- name
- status
```

```text
work_items
- id
- project_id
- external_id
- title
- status
- priority
- created_at
- started_at
- completed_at
- updated_at
```

## 11.10 Operational Requests

```text
operational_requests
- id
- organisation_id
- department_id
- source_id
- external_id
- category
- status
- priority
- created_at
- resolved_at
```

## 11.11 Synchronisation Runs

```text
sync_runs
- id
- data_source_id
- status
- started_at
- completed_at
- records_processed
- records_failed
- cursor_before
- cursor_after
- error_summary
```

## 11.12 Audit Logs

```text
audit_logs
- id
- organisation_id
- actor_id
- action
- resource_type
- resource_id
- metadata
- created_at
```

## 11.13 Data Modelling Requirements

- Stable internal identifiers.
- Organisation-level data isolation.
- Foreign-key integrity.
- Appropriate uniqueness constraints.
- Indexed analytical fields.
- UTC timestamps.
- Explicit soft-deletion or retention policies where necessary.
- Versioned migrations.
- Documented relationships.

---

# 12. Security and Governance

Security is a fundamental product requirement.

## 12.1 Authentication

- Secure password hashing.
- Session or token lifecycle management.
- Secure credential handling.
- Account status management.
- Optional SSO extension.

## 12.2 Authorisation

Implement role-based access control.

Initial roles:

| Role | Access |
|---|---|
| Administrator | Platform administration |
| Executive | Organisation-wide permitted analytics |
| Department Manager | Authorised departmental information |
| Operations Analyst | Operational analytics |
| Engineering Analyst | Engineering analytics |
| Viewer | Read-only permitted dashboards |

Permissions must be checked in backend services.

## 12.3 Multi-Tenancy

Every organisation-owned record must be scoped to its organisation.

Cross-organisation data access must be prevented at the application and data-access layers.

## 12.4 Credential Management

- Encrypt provider credentials at rest.
- Never log access tokens.
- Restrict credential access to ingestion services.
- Support credential rotation.
- Remove credentials when integrations are disconnected.
- Use a dedicated secret manager in production where available.

## 12.5 Data Protection

- TLS for data transmission.
- Least-privilege access.
- Data minimisation.
- Retention policies.
- Secure deletion.
- Audit logging.
- Sensitive-field restrictions.

## 12.6 AI Governance

- Apply permissions before analytical queries.
- Restrict available tools.
- Validate function arguments.
- Limit returned records.
- Prevent sensitive information leakage.
- Record analytical tool usage.
- Do not permit autonomous employment decisions.

## 12.7 Engineering Activity Privacy

Engineering activity data must be interpreted at the workflow and aggregate levels.

The product must not present commit counts, review counts, calendar activity, or message volumes as reliable measures of individual productivity.

---

# 13. Non-Functional Requirements

## Performance

Initial proposed targets:

- Dashboard initial response: under 2 seconds for representative cached workloads.
- Common analytical queries: under 3 seconds.
- API p95 latency: under 500 ms for ordinary non-analytical endpoints.
- Background ingestion must not block user-facing requests.

These targets must be validated with documented workloads.

## Reliability

- Idempotent ingestion.
- Retry with exponential backoff.
- Graceful external API failure handling.
- Transactional persistence.
- Health checks.
- Background job recovery.
- Structured error handling.

## Scalability

- Pagination.
- Efficient indexes.
- Connection pooling.
- Bounded concurrent ingestion.
- Query optimisation.
- Background processing.
- Horizontal scaling of ingestion workers where necessary.

## Accessibility

- Keyboard navigation.
- Semantic HTML.
- Accessible forms.
- Appropriate colour contrast.
- Screen-reader support.
- Alternative representations for charts.

## Maintainability

- Clear module boundaries.
- Consistent naming.
- Automated tests.
- Documented decisions.
- Reproducible builds.
- Consistent code formatting.
- Dependency management.

---

# 14. Testing Strategy

## 14.1 Unit Tests

Test:
- Connector transformations.
- Validation rules.
- Metric calculations.
- Permission evaluation.
- Data normalisation.
- Business logic.

## 14.2 Integration Tests

Test:
- PostgreSQL persistence.
- API endpoints.
- External connector behaviour using fixtures.
- Synchronisation lifecycle.
- Retry mechanisms.
- Data consistency.

## 14.3 End-to-End Tests

Demonstrate:

1. Administrator creates a data source.
2. Connector authenticates.
3. Data is synchronised.
4. Records are validated and persisted.
5. Analytics are calculated.
6. Dashboard displays results.
7. AI answers a question using approved tools.
8. User permissions are enforced.
9. Audit logs record relevant actions.

## 14.4 Security Tests

- Unauthorised access.
- Cross-organisation access.
- Privilege escalation.
- Credential exposure.
- SQL injection.
- Malformed input.
- AI tool misuse.
- Sensitive data leakage.

## 14.5 Performance Tests

Test:
- Large ingestion batches.
- Concurrent API requests.
- Pagination.
- Analytical queries.
- Synchronisation throughput.
- Database performance.

## 14.6 AI Evaluation

Maintain a dataset of representative analytical questions.

Evaluate:
- Correct tool selection.
- Correct metric selection.
- Numerical accuracy.
- Evidence completeness.
- Permission enforcement.
- Appropriate uncertainty.
- Resistance to prompt injection.

AI correctness must be evaluated against known query results, not subjective answer quality alone.

---

# 15. Observability

WorkScope must provide visibility into its own operation.

## 15.1 Application Metrics

- Request volume.
- Request latency.
- HTTP error rates.
- Database connection utilisation.
- Background job duration.
- Worker health.

## 15.2 Ingestion Metrics

- Records retrieved.
- Records processed.
- Records rejected.
- Synchronisation duration.
- API rate-limit events.
- Retry counts.
- Connector failure rates.

## 15.3 AI Metrics

- Query volume.
- Tool execution duration.
- Tool failures.
- Response latency.
- Token consumption.
- Evaluation scores.

Avoid collecting unnecessary sensitive prompt or employee information in telemetry.

## 15.4 Tools

- OpenTelemetry.
- Prometheus.
- Grafana.
- Structured Go logging.

---

# 16. MVP Scope

The MVP must demonstrate the complete journey from disconnected information to actionable intelligence.

## 16.1 Required Features

**Platform**
- Organisation management.
- Authentication.
- Role-based permissions.
- PostgreSQL persistence.

**Integrations**
- CSV ingestion.
- GitHub connector.
- Connector configuration.
- Manual synchronisation.
- Incremental synchronisation.
- Retry and error handling.
- Synchronisation history.

**Data Platform**
- Normalisation.
- Deduplication.
- Data validation.
- External identity mapping.
- Data lineage.

**Analytics**
- Engineering overview.
- Issue trends.
- Pull request metrics.
- Internal operations analytics using synthetic CSV records.
- Historical comparisons.

**Frontend**
- Dashboard.
- Engineering analytics.
- Operations analytics.
- Integration management.
- Synchronisation history.

**AI**
- Natural-language analytical interface.
- Approved analytical tools.
- Evidence-backed responses.
- Permission-aware queries.

**Engineering**
- Automated tests.
- OpenAPI documentation.
- Docker Compose.
- CI/CD.
- Structured logging.
- Basic observability.
- Security documentation.

## 16.2 Out of Scope

- Full HR management.
- Payroll.
- Recruitment.
- Employee surveillance.
- Automated performance reviews.
- Automated employment decisions.
- Complex workflow orchestration.
- Dozens of integrations.
- Advanced predictive ML.
- Kubernetes as a mandatory MVP dependency.

---

# 17. Implementation Roadmap

The project should be implemented in milestones based on working functionality, not merely elapsed weeks.

## Milestone 1 — Engineering Foundation

Deliverables:

- Repository setup.
- Go application bootstrap.
- PostgreSQL integration.
- Database migrations.
- Configuration management.
- Structured logging.
- Health endpoints.
- Authentication.
- Organisation model.
- Docker development environment.

**Acceptance criteria:** Another developer can clone the repository, start the environment, and successfully authenticate.

## Milestone 2 — Data Integration

Deliverables:

- Connector interface.
- CSV connector.
- GitHub connector.
- Authentication and credential handling.
- Pagination.
- Incremental synchronisation.
- Retry mechanisms.
- Sync history.

**Acceptance criteria:** A connected source can synchronise records repeatedly without creating duplicates.

## Milestone 3 — Data Modelling and Analytics

Deliverables:

- Canonical data model.
- External identity mapping.
- Engineering records.
- Operational records.
- Metric definitions.
- Analytical queries.
- Historical comparisons.

**Acceptance criteria:** Imported records can produce repeatable, verifiable analytical results.

## Milestone 4 — Frontend Application

Deliverables:

- Application shell.
- Overview dashboard.
- Engineering analytics.
- Operations analytics.
- Integration management.
- Filters and drill-down.
- Accessible charts.

**Acceptance criteria:** An authorised user can explore actual persisted data through the interface.

## Milestone 5 — AI Intelligence

Deliverables:

- AI query interface.
- Tool calling.
- Metric lookup.
- Analytical comparisons.
- Evidence-backed responses.
- Permission enforcement.
- Evaluation tests.

**Acceptance criteria:** A user can ask a supported analytical question and receive an answer whose numerical claims match the underlying query results.

## Milestone 6 — Production Engineering

Deliverables:

- Comprehensive test suite.
- CI/CD.
- OpenTelemetry.
- Prometheus.
- Grafana.
- Security review.
- Performance benchmarks.
- Deployment documentation.
- Operational runbook.

**Acceptance criteria:** The application can be deployed reproducibly, monitored, tested, and operated by another engineer.

---

# 18. Repository Structure

```text
workscope/
│
├── apps/
│   └── web/
│       ├── src/
│       │   ├── components/
│       │   ├── features/
│       │   ├── layouts/
│       │   ├── hooks/
│       │   ├── services/
│       │   └── types/
│       └── package.json
│
├── services/
│   ├── api/
│   │   ├── cmd/
│   │   ├── internal/
│   │   │   ├── auth/
│   │   │   ├── organisation/
│   │   │   ├── integrations/
│   │   │   ├── engineering/
│   │   │   ├── delivery/
│   │   │   ├── operations/
│   │   │   ├── analytics/
│   │   │   ├── intelligence/
│   │   │   └── audit/
│   │   ├── migrations/
│   │   └── tests/
│   │
│   └── ingestion/
│       ├── cmd/
│       ├── internal/
│       ├── connectors/
│       └── tests/
│
├── ai/
│   ├── prompts/
│   ├── tools/
│   ├── evaluation/
│   └── tests/
│
├── docs/
│   ├── ARCHITECTURE.md
│   ├── DATA_MODEL.md
│   ├── SECURITY.md
│   ├── API.md
│   ├── DECISIONS.md
│   ├── METRICS.md
│   └── RUNBOOK.md
│
├── deployments/
│   ├── docker/
│   └── monitoring/
│
├── scripts/
│
├── .github/
│   └── workflows/
│
├── docker-compose.yml
├── Makefile
├── .env.example
├── product.md
└── README.md
```

The architecture should remain simple until actual requirements justify further separation.

---

# 19. Demonstration Scenario

## Scenario: A Distributed Technology Organisation

Use a fictional technology company with:

- 250 employees.
- 8 departments.
- 20 teams.
- Multiple GitHub repositories.
- Several Jira projects.
- Internal operational support requests.

All records must be synthetic.

### Step 1 — Connect

An administrator connects GitHub and imports organisational and operational records through CSV.

### Step 2 — Synchronise

WorkScope retrieves records, validates them, normalises them, and persists them.

The integration dashboard displays:
- Connector health.
- Synchronisation status.
- Records processed.
- Failed records.
- Last successful synchronisation.

### Step 3 — Analyse

An executive views:
- Engineering issue trends.
- Pull request review duration.
- Work-item cycle times.
- Operational request resolution.

### Step 4 — Investigate

A manager notices that unresolved issues are increasing.

They filter by repository, category, and reporting period.

### Step 5 — Ask the AI Analyst

The manager asks:

"Which repositories contributed most to the increase in unresolved issues this quarter?"

WorkScope:
- Identifies the relevant metric.
- Retrieves authorised repository data.
- Compares reporting periods.
- Identifies the largest changes.
- Produces an evidence-backed explanation.
- Links to the underlying analytical results.

### Step 6 — Verify

The manager inspects the figures and their underlying source information.

### Step 7 — Monitor

The administrator reviews connector health, service metrics, and audit logs.

This demonstration must show a functioning product, not mocked analytical outputs.

---

# 20. Definition of Done

A feature is complete only when:

- Its requirements are documented.
- Acceptance criteria are defined.
- Implementation is complete.
- Relevant automated tests pass.
- Error handling is implemented.
- Security implications are addressed.
- API documentation is updated.
- Observability is considered.
- Relevant documentation is updated.
- Code has been reviewed.

A release must have reproducible build and deployment instructions.

---

# 21. Portfolio and Open-Source Strategy

WorkScope should be developed as a public engineering project.

## Repository Standards

- Apache-2.0 licence.
- Detailed README.
- Architecture diagrams.
- Product specification.
- Database documentation.
- OpenAPI specification.
- Setup instructions.
- Docker Compose.
- Example environment configuration.
- Automated CI.
- Meaningful commit history.
- Contribution guidelines.
- Issue templates.

## Demonstration Assets

The final repository should contain:

1. A short product demonstration.
2. Dashboard screenshots.
3. Architecture diagrams.
4. API documentation.
5. Sample synthetic datasets.
6. Test reports.
7. Performance benchmark methodology.
8. Example AI analytical conversations.

## Engineering Communication

Document important decisions, including:

- Why Go was selected.
- Why PostgreSQL was selected.
- Why the application uses a modular architecture.
- How connector interfaces work.
- How idempotency is implemented.
- How analytics are calculated.
- How AI queries are restricted.
- How tenant isolation is enforced.

The objective is to make the engineering decisions understandable to another developer.

---

# 22. Final Product Positioning

**WorkScope — Organisational Operations Intelligence**

WorkScope connects organisational systems, unifies fragmented operational data, and provides the analytical tools needed to understand how an organisation works.

By combining reliable data integration, structured analytics, interactive visualisation, and evidence-backed AI, WorkScope helps organisations identify operational patterns and make better-informed decisions.

It is designed as an extensible intelligence layer that works alongside existing enterprise software.

---

# 23. Engineering North Star

WorkScope must demonstrate the ability to take a complex internal business problem from specification to a working, deployable software platform.

The project should provide demonstrable evidence of:

1. Production-oriented Go backend engineering.
2. API integration and connector design.
3. Data ingestion and normalisation.
4. Relational data modelling.
5. Analytical query design.
6. Modern frontend engineering.
7. Data visualisation.
8. Applied LLM engineering.
9. Security and data governance.
10. Automated testing.
11. Observability and operational reliability.
12. Technical documentation and ownership.

**The final objective is not to build the largest application possible. It is to build a focused, reliable, technically substantial product that solves a recognisable organisational problem and can be understood, tested, operated, and extended by other engineers.**