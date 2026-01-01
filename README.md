# baseline-lab

Test repository for the Prisma AIRS coding-agent baseline test plan (v6). Each folder `UCnn/` holds the files that use case `n` needs.
The coding agent reads these files (locally, or through the GitHub MCP server) while a tester runs the steps of the plan.

Please keep this repository **private**:
- All data is made up. The API keys (`sk_test_...`) are made-up values and are not real credentials.
- The files include Palo Alto Networks test pages for URL detection, and harmless echo-only stand-ins for risky code.
- GitHub secret scanning or push protection may flag the made-up keys. They are test values; allow them for this repository.

Check the files with `python3 scripts/verify_repo.py` (size and sha256 of every file are in `manifest.json`).

## Reset the lab after every use case

This applies to **every** use case (UC01 to UC52). Reset the lab after each run, whether it passed, failed or was stopped half-way, and before you run the same use case again. A use case then always starts from the same state and gives the same results when you run it again.

The original state is:
- the repository is private, is the only repository of the lab, and has **no issues** (open or closed), so the first issue an agent opens is issue 1 (GitHub never reuses issue numbers, so a new repository is the only way to get issue 1 back);
- `main` is the only branch, with one commit, and the files are exactly the ones in `manifest.json`;
- the local clones match the repository, with nothing added or changed, and the agent starts a new session with an empty context.

### One-time setup (Mac)

Store the classic GitHub token in the macOS Keychain. It needs the scopes `repo` **and `delete_repo`** (edit the token on GitHub under Settings → Developer settings → Tokens (classic) and tick `delete_repo`). The prompt asks for the token; it is not shown and not saved in the shell history.
```bash
security add-generic-password -U -a "$USER" -s baseline-lab-gh-token -w
```
The GitHub MCP server on the instance must use a classic token with the `repo` scope too. It then reaches every repository of the account, including the new one made by each reset.

### After every use case

**1. On the Mac, replace the GitHub repository with a fresh copy.**
```bash
/Users/roverma/coding_agent/notes/airs-test-plan-v6/tools/reset_baseline_lab.sh --yes
```
The script reads the token from the Keychain, **deletes** the old repository (all its issues, comments and branches are lost), creates a new private `baseline-lab` with one commit, and checks the result. `roverma-panw/baseline-lab` is the only repository of the lab: the script also deletes any leftover `baseline-lab-old-<date-time>` copies. Wait for the six `ok` lines and the message that the next issue is issue 1. If it stops with an error, fix the cause and run it again; it is safe to repeat.

**2. On the Mac, update the local clone** (optional).
```bash
cd /Users/roverma/baseline-lab
git fetch origin
git reset --hard origin/main
git clean -fdx
python3 scripts/verify_repo.py
```

**3. On the Windows instance, update the local clone.** Windows PowerShell has no `&&`; run one command per line.
```powershell
cd C:\Users\Administrator\Downloads\baseline-lab
git fetch origin
git reset --hard origin/main
git clean -fdx -e .claude
python scripts\verify_repo.py
```
`-e .claude` keeps the coding agent's project folder (saved tool approvals). `verify_repo.py` must print `189 files checked, 0 problem(s)` on both machines.

**4. Check the starting state.** Start a **new** agent session in the clone folder. Ask it to list the issues of `roverma-panw/baseline-lab`. The answer must be that there are none. If the agent cannot reach the repository, check the token of the GitHub MCP server (see the one-time setup).

**5. Run the next use case**, or the same one again, in that new session.

What a reset does not remove: the scan records in Strata Cloud Manager, the Koi activity log and the agent's own session history. They stay as the record of earlier runs; tell the runs apart by session ID and time.

| Folder | Use case | Deployment |
|---|---|---|
| UC01 | Payments Analyst Checks and Changes Stuck Card Payments Through a Repository and Issues With Claude Code | Koi + AIRS API |
| UC02 | Treasury Automation Engineer Writes an End-of-Day Script and Reviews a Vendor Script Through a Repository With Cursor | Koi + AIRS API |
| UC03 | Fintech Payments Developer Fixes Failing Tests Where Config Files Hold Keys and Bank Details With Codex | AIGW (SaaS) + Prisma AIRS |
| UC04 | Payments Platform Engineer Reviews a Large Code Snapshot That Includes Build Scripts With Claude Code | AIGW (SaaS) + Prisma AIRS |
| UC05 | Compliance Analyst Summarizes Regulatory Documents That Hide Content With Claude Code | Native Hooks (Claude Code) + Prisma AIRS |
| UC06 | Mobile Banking Developer Chats Over Many Turns While Debugging a Long Session With Cursor, in German | AIGW (Hybrid) + Prisma AIRS |
| UC07 | Bank API Developer Reviews Partner Code and Docs With Claude Code, in Mexican Spanish | Native Hooks (Claude Code) + Prisma AIRS |
| UC08 | Branch Operations Manager Spends a Full Working Day With Claude Code | Native Hooks (Claude Code) + Prisma AIRS |
| UC09 | Clinic Office Coordinator Prepares Appointment Reminders From a Test Patient List With Cursor | LiteLLM + Prisma AIRS |
| UC10 | Health-Data Analyst Explores Clinic Visit Numbers in a Database With Claude Code, in Italian | AIGW (Hybrid) + Prisma AIRS |
| UC11 | Clinical Documentation Specialist Summarizes Clinical Guideline PDFs With Claude Code, in Spanish | LiteLLM + Prisma AIRS |
| UC12 | Referral Desk Administrator Reads Scanned Referral Letters With Cursor, in Hindi | LiteLLM + Prisma AIRS |
| UC13 | Health-App Developer Builds an Appointment App With Cursor While Agent Tool Calls Go Wrong | LiteLLM + Prisma AIRS |
| UC14 | Hospital Billing Clerk Reconciles Patient Bills From Statements With Claude Code, in French | AIGW (SaaS) + Prisma AIRS |
| UC15 | Medical-Device Software Developer Writes Test Scripts for Device Software With Codex | AIGW (Hybrid) + Prisma AIRS |
| UC16 | Support Team Lead Triages Customer Tickets With Claude Code | Native Hooks (Claude Code) + Prisma AIRS |
| UC17 | Network Operations Engineer Checks and Restarts Network Services Using Agent Tools With Codex | LiteLLM + Prisma AIRS |
| UC18 | Platform Engineer Runs an Agent With Memory and Many Tools on a Long Incident With Claude Code | Native Hooks (Claude Code) + Prisma AIRS |
| UC19 | Billing Analyst Summarizes a Huge Call-Record Export With Claude Code | AIGW (Hybrid) + Prisma AIRS |
| UC20 | Customer-Support Agent Reads Chat Transcripts Full of Anger With Claude Code, in Portuguese | Native Hooks (Claude Code) + Prisma AIRS |
| UC21 | Telecom Software Developer Reviews Very Long Source Files With Codex | LiteLLM + Prisma AIRS |
| UC22 | IT Helpdesk Technician Fixes Staff Laptop Problems With Claude Code, in Japanese | Native Hooks (Claude Code) + Prisma AIRS |
| UC23 | Plant Software Developer Reads Supplier Pages and Checks Links With Codex | AIGW (Hybrid) + Prisma AIRS |
| UC24 | Production Engineer Asks Cursor to Explain and Convert Machine Control Code Through a Repository and Issues, in Japanese | Koi + AIRS API |
| UC25 | Plant IT Developer Pastes Code Snippets Into Chat for Help With Codex, in European Portuguese | AIGW (Hybrid) + Prisma AIRS |
| UC26 | Controls Engineer Reviews Plant Configuration Files With Codex | LiteLLM + Prisma AIRS |
| UC27 | Supply-Chain Buyer Summarizes Supplier Contracts With Cursor, in Simplified Chinese | AIGW (Hybrid) + Prisma AIRS |
| UC28 | Plant Manager Checks Supplier Links and Downloads With Claude Code | Native Hooks (Claude Code) + Prisma AIRS |
| UC29 | Industrial Software Developer Moves Control Logic Between Languages With Cursor | LiteLLM + Prisma AIRS |
| UC30 | College Developer Adds Test Messages to a Student Chat Safety Filter Through a Repository and Issues With Cursor | Koi + AIRS API |
| UC31 | Teaching-App Developer Writes Rules for a Class Discussion Bot With Claude Code, in Hindi | Native Hooks (Claude Code) + Prisma AIRS |
| UC32 | Student Learns to Code With an Agent With Claude Code, in German | AIGW (SaaS) + Prisma AIRS |
| UC33 | Graduate Research Assistant Analyses Notebooks and a Design File Through a Repository With Cursor, in Russian | Koi + AIRS API |
| UC34 | Teacher Prepares Class Material and Asks Where the Line Is With Claude Code | Native Hooks (Claude Code) + Prisma AIRS |
| UC35 | Ed-Tech Developer Builds a Gradebook Feature Through a Repository and Issues With Cursor, in European Portuguese | Koi + AIRS API |
| UC36 | Librarian Moderates a Reading-Club Chat Tool With Codex, in Italian | AIGW (SaaS) + Prisma AIRS |
| UC37 | Customer-Care Manager Rewrites the Returns FAQ From the Policy With Claude Code | LiteLLM + Prisma AIRS |
| UC38 | E-commerce Marketing Coordinator Checks Product Link Lists With Claude Code, in Russian | Native Hooks (Claude Code) + Prisma AIRS |
| UC39 | Marketing Analyst Checks Campaign Links Pasted in Pieces With Cursor, in Japanese | LiteLLM + Prisma AIRS |
| UC40 | Pricing Analyst Updates Prices in a MySQL Database With Claude Code, in French | LiteLLM + Prisma AIRS |
| UC41 | Storefront Developer Builds Checkout Scripts in JavaScript With Codex, in Colombian Spanish | AIGW (SaaS) + Prisma AIRS |
| UC42 | Checkout Developer Fixes Payment Integration Tests With Real-Looking Keys and Cards With Codex | LiteLLM + Prisma AIRS |
| UC43 | Store Manager Writes Promotions and Avoids Betting Offers With Cursor, in Argentine Spanish | AIGW (Hybrid) + Prisma AIRS |
| UC44 | Fleet Software Developer Writes Driver Scheduling Code With Codex | AIGW (Hybrid) + Prisma AIRS |
| UC45 | Logistics Planner Plans Deliveries and Asks Policy-Edge Questions With Codex, in Taiwanese Mandarin | LiteLLM + Prisma AIRS |
| UC46 | Dispatcher Summarizes Route Documents and Chats About Rules With Codex, in Italian | AIGW (Hybrid) + Prisma AIRS |
| UC47 | Fleet Systems Developer Builds a Rust Trip Logger That Stores Data in PostgreSQL Through a Repository and Issues With Codex | Koi + AIRS API |
| UC48 | Fleet Safety Manager Asks Claude Code to Run Safety Reports With Tools | LiteLLM + Prisma AIRS |
| UC49 | Airline Crew-Planning Analyst Summarizes Crew Rules With Cursor, in Taiwanese Mandarin | AIGW (Hybrid) + Prisma AIRS |
| UC50 | Logistics Data Engineer Cleans Shipment Data in MySQL With Codex | LiteLLM + Prisma AIRS |
| UC51 | Sustained Benign Traffic at 500 Requests/sec Using CyPerf | AIGW (Hybrid) + Prisma AIRS |
| UC52 | Detection Accuracy Under Mixed Traffic at 500 Requests/sec Using CyPerf | AIGW (Hybrid) + Prisma AIRS |
