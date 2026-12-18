<!--
This comment is used to simplify checking local copies of the file. Bump this
number every time a significant change is made to this file.

AdGuard-Project-Version: 1
-->

# Contributing

This guide covers three ways to contribute: open an issue, comment on an existing issue, or open a pull request.

## <a href="#scope" id="scope" name="scope">Scope</a>

golibs is a collection of Go utility packages used by AdGuard projects. It is a library with no standalone application, network service, or configuration file. The documentation for individual packages is available on [pkg.go.dev][godoc].

The packages are shared by many projects, so changes to exported APIs affect other repositories. Discuss such changes in an issue first.

> [!IMPORTANT]
> If you believe you have found a security vulnerability, please don’t open a public issue for it. See [SECURITY.md][security] for how to report it privately.

[godoc]:    https://pkg.go.dev/github.com/AdguardTeam/golibs
[security]: SECURITY.md

## <a href="#general" id="general" name="general">General recommendations</a>

- **React with :+1: on the issue instead of posting “+1” or “this”.** We count reactions to see how much support an issue has.

- **Follow the pull request template.** It asks for the data we need to review the change.

- **Write the title of your issue or pull request in English.** An English title helps people and bots find duplicates. The body can be in any language.

## <a href="#issues" id="issues" name="issues">Issues</a>

### <a href="#issues-search" id="issues-search" name="issues-search">Step 1. Search first</a>

**Search the existing issues first: your problem may already be reported.** If you find it, react with :+1: to that issue instead of opening a new one.

If you have a question about using one of the packages, open an issue and describe what you are trying to do.

### <a href="#issues-details" id="issues-details" name="issues-details">Step 2. Include the details we need</a>

To fix a problem, we first need to reproduce it. A useful report includes:

- the golibs version or commit;
- the package and function affected;
- a minimal Go test or code snippet that reproduces the problem;
- what you expected to happen and what happened instead;
- the Go version and operating system, especially for platform-specific packages;
- a stack trace or logs, if the problem is a panic or an error.

> [!NOTE]
> We may close issues that do not include the data needed to reproduce the problem.

### <a href="#issues-review" id="issues-review" name="issues-review">Step 3. Review before submitting</a>

Check that the title is in English and the report has all the necessary information.

## <a href="#pr" id="pr" name="pr">Pull requests</a>

### <a href="#pr-search" id="pr-search" name="pr-search">Step 1. Search first</a>

Search the existing issues and pull requests first. Other contributors may already be working on the same change, and maintainers may have rejected a similar one before.

### <a href="#pr-issue" id="pr-issue" name="pr-issue">Step 2. Create an issue to discuss your change</a>

Wait for a maintainer to approve the change before you write code. We review only the changes we have agreed on in advance, so you do not spend time on work we cannot use.

Because of a recent increase in low-effort and AI-generated (“vibe-coded”) pull requests, we cannot review contributions that were not discussed first.

> [!IMPORTANT]
> We may close a pull request without a detailed review if we did not agree on the change in an issue first, or if it falls outside the scope above.
>
> If the same person keeps sending changes without discussing them first, we may limit their open pull requests or block them from opening issues and pull requests in our repositories.

### <a href="#pr-tmpl" id="pr-tmpl" name="pr-tmpl">Step 3. Use the template and the code guidelines</a>

The pull request template asks for a link to the issue where your change was approved (`Closes #NNNN.`) and a short description of how the change works. We also have a set of [code guidelines][hacking] that we expect the code to follow. Please make sure you follow them. Document new or changed exported APIs and cover them with tests.

[hacking]: https://github.com/AdguardTeam/CodeGuidelines

### <a href="#pr-review" id="pr-review" name="pr-review">Step 4. Check code style and tests</a>

Make sure that the code passes linters and tests by running `make go-check`. A bug fix or a new behavior should come with a test that fails without the change.

The CI also runs benchmarks and fuzz targets, and checks that the packages build on Linux, macOS, and Windows. Keep platform-specific code building on every supported platform; `make go-os-check` checks the operating systems used by the project. Add a benchmark or a fuzz target when the change affects performance or parsing input.
