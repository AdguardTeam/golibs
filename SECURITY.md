<!--
This comment is used to simplify checking local copies of the file. Bump this
number every time a significant change is made to this file.

AdGuard-Project-Version: 1
-->

# Security Policy

## <a href="#scope" id="scope" name="scope">Scope</a>

golibs is a collection of Go utility packages used by other programs. It has no standalone application, network listeners, or configuration files. We assume that the host application and its operator are trusted, and that the application decides what data to pass to the library.

The attacker we design against is the author of untrusted input that a host application passes to a package, such as hostnames, URLs, HTTP headers, file paths, or data read from a hosts file. Such input must not crash the process, cause unbounded CPU or memory consumption, or let invalid data pass validation.

Problems in the host application, its configuration, or the services it exposes are out of scope.

The closer a report matches the threat model above, the faster we act on it. See [How we triage reports](#triage).

## <a href="#report" id="report" name="report">Reporting vulnerabilities</a>

Please report vulnerabilities through [GitHub Security Advisories][advisories].

> [!IMPORTANT]
> Please don’t open public issues for security vulnerabilities.

Please attach a minimal reproduction: a failing Go test or a small Go program that imports the affected package. Tell us what data the attacker controls and what they need.

### <a href="#report-email" id="report-email" name="report-email">Email</a>

You can also send a copy of your report by email to <security@adguard.com>. To make sure that your report reaches us, please:

1. Include the words “golibs” and “vulnerability” in the subject line as well as a short description of the vulnerability. For example:

   > golibs hostsfile vulnerability: panic on a malformed line

1. Make sure that the message body contains a clear description of the vulnerability.

1. Keep the report short: describe the problem and how to reproduce it.

If we have not replied within 7 days, send a follow-up to <security@adguard.com> with the word “vulnerability” in the subject line.

> [!TIP]
> See also AdGuard’s [Responsible Disclosure Program (PDF)][rdp].

[advisories]: https://github.com/AdguardTeam/golibs/security/advisories/new
[rdp]:        https://agrd.io/rdp

## <a href="#triage" id="triage" name="triage">How we triage reports</a>

We read every report and reply to each one that describes a concrete, reproducible problem. If the report matches the threat model above, we aim for a fix in a regular release and credit you in the advisory.

If a similar report has already been submitted, we will inform you about that.

Some reports only make sense with an attacker who can send unlimited input, or who already controls the host application, its configuration, or the source of the data it passes to the library. For such reports, we may not publish an advisory. If you are not sure where your report falls, write to <security@adguard.com> and describe the issue.
