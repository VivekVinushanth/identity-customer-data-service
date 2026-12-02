# Customer data

The Customer Data Directory (CDD) collects and unifies data about your end users
across every interaction with your applications. It gives each user a single
profile that represents who they are and what they have done across your
applications.

On premises, CDD runs as its own service beside a WSO2 Identity Server: the
Identity Server signs users in and issues tokens, and CDD keeps the profiles.

> **Draft, kept here for now.** This is the product documentation for
> deploying and using CDD. It lives in this repository until it moves to the
> Identity Server documentation. Sections marked **To complete** are not
> written yet.

## What you can do with it

- **Capture anonymous activity:** what a visitor favorites, submits or browses,
  before they create an account or sign in.
- **Keep the data when they sign up:** the anonymous profile merges into the
  user's permanent one at sign-in, so activity from before the account existed
  is carried over.
- **Unify a person across devices and applications:** linked by the `user_id`
  after sign-in, or by a matching identifier, such as an email address, before
  sign-in.
- **Control what a profile holds and how it merges:** profile attributes, data
  types and merge rules, including whether values accumulate or are replaced.

## Where to start

| Read | What it covers |
|---|---|
| [Set up CDD](setup/install/install.md) | install CDD and connect it to the Identity Server |
| [Profiles](concepts/profiles.md) | the shape of a profile, and how anonymous and permanent profiles relate |
| [Profile attributes](concepts/profile-attributes.md) | attribute types, mutability and merge strategies |
| [Unification rules](concepts/unification-rules.md) | when two profiles are merged into one |
| [Use cases](use-cases/index.md) | common integration patterns |

## Documentation

| Section | Pages |
|---|---|
| Concepts | [Profiles](concepts/profiles.md) · [Profile attributes](concepts/profile-attributes.md) · [Unification rules](concepts/unification-rules.md) |
| Manage | [Manage profile attributes](manage/manage-profile-attributes.md) · [Manage unification rules](manage/manage-unification-rules.md) · [Configure matching confidence](manage/configure-matching-confidence.md) · [Review profile matches](manage/review-profile-matches.md) |
| Use cases | [Use cases](use-cases/index.md) · [Unify anonymous and registered profiles](use-cases/self-registration.md) · [Accumulate data across multiple devices](use-cases/cross-device.md) · [Stitch user profiles across websites](use-cases/lead-stitching.md) |
| Setup: Install | [Install](setup/install/install.md) · [Run](setup/install/run.md) · [Get updates](setup/install/get-updates.md) |
| Setup: Configure | [Connect to the Identity Server](setup/configure/connect-identity-server.md) · [Organizations](setup/configure/organizations.md) · [Hostnames, cookies and CORS](setup/configure/hostnames-cookies-cors.md) · [Databases](setup/configure/databases.md) · [Message queue](setup/configure/message-queue.md) · [Configuration reference](setup/configure/configuration-reference.md) |
| Setup: Secure | [Certificates](setup/secure/certificates.md) · [Secrets](setup/secure/secrets.md) · [Security guidelines](setup/secure/security-guidelines.md) |
| Setup: Deploy | [Architecture](setup/deploy/architecture.md) · [Product compatibility](setup/deploy/product-compatibility.md) · [Deployment patterns](setup/deploy/deployment-patterns.md) · [Containers](setup/deploy/containers.md) · [Monitor](setup/deploy/monitor.md) · [Backup and recovery](setup/deploy/backup-and-recovery.md) · [Upgrade](setup/deploy/upgrade.md) · [Deployment checklist](setup/deploy/deployment-checklist.md) |
