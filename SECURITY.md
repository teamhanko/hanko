# Security Policy

## Reporting a Vulnerability

If you discover a security vulnerability, we appreciate any information about it so that we can fix the problem as soon as possible.

Please report it privately. We prefer reports as GitHub security advisories: open one through "Report a vulnerability" in the [Security tab](https://github.com/teamhanko/hanko/security/advisories/new) of this repository. If you don't have a GitHub account, email us at security@hanko.io instead.

- We will keep your report confidential and will not share your personal information with any third party without your consent
- We will keep you informed of the progress until the problem is resolved

Before you submit, please read the guidelines below. Reports that don't follow them take much longer to triage. We may close a report without further investigation if we cannot reproduce the problem with the steps it gives, or if its claims don't match the code.

## Report Guidelines

### One problem per report

Each report must describe exactly one vulnerability. If you found several problems that can each be exploited and reproduced on their own, submit one report per problem, even if they are in the same area of the code. Only describe several problems in one report if they can only be exploited together.

### Reproduce it against a running instance

A report must show that the vulnerability can be exploited in a running Hanko instance, not only that the code looks wrong.

- State the exact version or commit you tested against. Use the latest release or the current `main` branch.
- State the configuration you used, and point out every setting that differs from the default.
- Give step-by-step instructions to reproduce the problem. Do not include every HTTP request and response, only those relevant to the attack. Describe the other steps in a sentence, e.g. "Register user A with a password and log in." or "Start a login flow and enter the email address of user B." Leave out headers and body fields that don't matter for the problem.
- Do not demonstrate the problem by modifying Hanko's code, mocking parts of it, or calling internal functions directly. If the problem cannot be triggered through the API or the user-facing flows, it is most likely not exploitable.

### Describe the attacker

State plainly:

- Who the attacker is, e.g. an unauthenticated visitor, a logged-in user, or a user of another tenant.
- What the attacker needs to have or control before the attack, e.g. an account, a token, a domain, or an identity provider.
- What the attacker gains that they could not get otherwise.

### Show the impact, don't extrapolate it

- Describe the impact you demonstrated. Do not chain hypothetical steps ("this could lead to ..., which could allow ...") unless you demonstrated each of them.
- If you include a CVSS score, give exactly one, as a complete CVSS 3.1 or 4.0 vector string, not both. Explain how you arrived at each metric. Several scores or a score without its vector can't be checked and only slow down triage. Do not rate a problem higher than what you demonstrated.

### Reference the code precisely

- If you point to code, link to the exact file and line at a specific commit.
- Only state how the code behaves after reading it. Do not infer behavior from function names, comments, or search results.

### Use Hanko's terminology

Name things the way Hanko names them: use the names of endpoints, configuration keys, flows, and other concepts as they appear in Hanko's code, API, and documentation. Do not make up your own names or labels for them. If you need to refer to something Hanko has no name for, describe it plainly instead of inventing a term. Every unfamiliar term in a report is something we have to translate back before we can evaluate it.

This also applies to established terms from standards such as OAuth, OpenID Connect, SAML, WebAuthn, or CVSS: use them as the standard defines them, and don't add your own labels or variants on top. For example, don't present a "defensible" and an "aggressive" CVSS 3.1 score, and don't write "Subsequent-System columns" when you mean CVSS 4.0's subsequent system impact metrics (`SC`, `SI`, `SA`).

The same applies to labels from your own setup, e.g. names for your test environment or IDs for your test cases. Avoid them where you can. If you use one, explain it where it first appears, and only refer to things the report has already introduced.

If you used a tool that isn't part of this repository, e.g. a command-line tool, a script, a library, a browser extension, a proxy, a scanner, or an online service, show exactly what you ran so that we can repeat it: the complete command, script, or request with its inputs in a fenced code block, followed by the relevant part of its output. Common tools need no explanation, e.g. curl, standard POSIX, Linux, or Windows commands, or a browser's developer tools; don't explain what they do or what their standard options mean. Link every other tool where it first appears, including tools made for security testing, and explain what it does and what its output shows, or link to documentation that covers exactly the commands and options you used. Always explain what the command itself doesn't show, e.g. what a custom script does, a non-default setting, or a manual step in a graphical tool.

### Format the report properly

Reports are read as Markdown, e.g. in a GitHub security advisory. Do not paste output from a terminal, an AI tool, or an agent without formatting it:

- Do not hard-wrap or cut off lines. Each paragraph is one line; requests, responses, logs, and code are complete.
- Put code, HTTP requests and responses, logs, and command output in fenced code blocks and declare their language, e.g. ` ```http `, ` ```go `, or ` ```shell `.
- Do not attach files to the description of a GitHub security advisory, they are not accessible to us there. Put their content into the advisory as fenced code blocks, or attach the files to a comment on the advisory instead.
- Escape or fence anything that Markdown would otherwise render, e.g. HTML tags, `<placeholders>`, `*`, or `_`.
- Put function names, function calls, including illustrative ones that don't appear in the code, and file names in backticks, e.g. `FetchAndParse`, `http.Get(metadataURL)`, or `backend/saml/service_metadata.go`.
- In a GitHub security advisory, format every table as a Markdown table with a header row and a separator row. Do not paste tables as plain text, aligned with spaces or tabs, or as output from another tool.
- Check the preview before you submit.

### Get to the point

Write plainly and directly. Every sentence should tell us something about the problem that the rest of the report doesn't already say.

- Start with a summary that states what is wrong, where, and what an attacker gains.
- Do not repeat the same point in different words, e.g. in a summary, an overview, and a conclusion.
- Leave out general explanations of the vulnerability class, filler, and boilerplate.
- Leave out descriptions of how you worked and assessments of your own process, e.g. "in an isolated lab audit" or "a human-reviewed, AI-assisted audit". They tell us nothing we can check. State the version and configuration you tested instead, as described above.
- Never add a reporter line, your name, or your handle to the report. GitHub records who submitted an advisory and credits them; for email reports, we credit the sender.
- Never add submission markers, tracking IDs, or reference numbers of your own. A GitHub security advisory already has its own ID, and we reply to email reports in the same thread.
- Never add hidden content, e.g. HTML comments (`<!-- ... -->`) or anything else that doesn't show in the rendered report. Everything in a report must be visible to its readers.
- A suggested fix is welcome but optional. If you suggest one, check it against how Hanko works today. Consider both single-tenant mode and multitenancy mode (`multi_tenancy.enabled`), and state what the fix changes in each for existing configurations, deployments, API clients, and stored data, and where it could introduce breaking changes or backward compatibility issues. List its pros and cons. Do not suggest fixes you haven't checked against the code.

### Out of scope

The following are not vulnerabilities in Hanko:

- Access to the Admin API or the Management API. Neither has authentication of its own; both must be protected by the operator. Anyone who can reach them is trusted.
- Anything that requires control over Hanko's configuration, its database, or the host it runs on.
- Problems that only occur with a configuration that contradicts our documentation.
- Vulnerabilities in dependencies, unless you show that the vulnerable code can be reached and exploited through Hanko.

## AI-Assisted Reports

You may use AI tools to find a vulnerability or to write up a report. You remain responsible for the report:

- Verify every claim in the report yourself, and reproduce the problem yourself as described above.
- Before you let an AI assistant write a report, make it read this file and follow the guidelines above.

We strongly discourage copying and pasting output from AI tools into a report. Such reports are long, repeat themselves, and contain claims nobody checked, which only slows down triage. Write the report yourself, or edit the output until it follows the guidelines above.

If you report to get credited, keep in mind that reports that are hard to triage get credited later, or not at all. We may close a report if triaging it takes too much effort, and if several reports describe the same problem, we may credit the one that is easier to triage.
