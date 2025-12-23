# Yiwen Individual Reflection

## What I Would Do Differently

### 1. Invest More Time in Design and Research

**What Happened:**
At the project's start, I misunderstood the observability stack architecture. We initially chose MySQL for log storage because didn't understand how Grafana, Loki, and the OpenTelemetry ecosystem work together. This led to building in the wrong direction.

**Impact:**
- Significant time spent implementing MySQL integration
- Had to refactor the entire logging pipeline
- Delayed progress on core features
- Created technical debt that needed cleanup

**What I Would Do Differently:**
- Research the standard observability stack before making technology decisions
- Study how Grafana integrates with Loki, Tempo, and Prometheus
- Prototype key integrations early to validate architectural choices
- Consult documentation and examples from similar projects (Istio, Linkerd)
- Spend the first week on design and proof-of-concept, not implementation

**Lesson Learned:**
Understanding the ecosystem and standard patterns upfront saves more time than rushing into implementation.

---

### 2. Make Smaller, Incremental Changes

**What Happened:**
I created large pull requests with many unrelated changes. When reviewing my own code later, I couldn't remember why certain modifications were made. This made code review difficult and reduced code quality.

**Impact:**
- Hard to review code thoroughly
- Difficult to identify and fix bugs
- Lost context on why decisions were made
- Teammate struggled to understand changes
- Made collaboration less effective

**What I Would Do Differently:**
- Break work into smaller, focused pull requests
- Each PR should address one concern (e.g., "Add tracing", "Implement log sampling")
- Write clear commit messages explaining the "why" behind changes
- Submit PRs incrementally: design → implementation → testing → documentation
- Use feature branches for large features, merge small pieces progressively
- Communicate with team before making structural changes

**Example of Better Approach:**
Instead of one large PR "Implement observability stack":
1. PR 1: Add OTLP log export structure
2. PR 2: Integrate with Alloy
3. PR 3: Add trace context propagation
4. PR 4: Implement log sampling

**Lesson Learned:**
Small, focused changes improve code quality, enable better collaboration, and make debugging easier.

---

### 3. Communicate Changes Before Implementation

**What Happened:**
I made significant architectural or implementation changes without discussing them with teammates first. I would decide on an approach, implement it, and then present the completed work. This sometimes led to conflicts with teammates' work or required rework because the approach didn't align with the team's direction.

**Impact:**
- Teammate spent lots of time reading my code and frustrated by unexpected changes
- Teammate had to adapt their code to my changes
- Reduced team cohesion and trust
- Made integration more difficult

**What I Would Do Differently:**
- Discuss proposed changes with the team before starting implementation
- Share design decisions in team meetings or chat
- Ask for feedback on approach before writing code
- Coordinate on who works on what to avoid conflicts
- Update team on progress regularly
- Use pull request descriptions to explain context and reasoning
- Be open to alternative approaches suggested by teammates

**Example of Better Approach:**
Before implementing log sampling:
1. Post design proposal in team chat
2. Discuss with team: alternatives, concerns, dependencies
3. Get alignment on approach
4. Then implement and submit incremental PRs

**Lesson Learned:**
Communication before implementation prevents conflicts, improves design quality, and makes the team more effective.

---

## Summary

The three most impactful changes I would make:

1. **Design first, code second:** Research and validate architectural decisions before implementation
2. **Small, incremental changes:** Break work into manageable pieces with clear purposes
3. **Communicate early and often:** Discuss changes with teammates before implementation

These changes would improve both the technical quality of the project and the effectiveness of team collaboration.