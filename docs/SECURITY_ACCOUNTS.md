# Repository & Account Security Guide (G8)

**Audience:** Founder (`code-war1`), usable from **phone or desktop**.  
**Purpose:** Eliminate the single point of failure where an automation bot pushes using the Founder's personal GitHub account. Going forward, the Founder's personal account (`code-war1`) is protected with hardware-backed 2FA / passkey and retains sole Admin/merge authority, while Grok pushes branches and opens pull requests through a **separate, least-privilege GitHub bot account** with **Write** access only.

> **Hard Security Rule:** NEVER store Personal Access Tokens (PATs), passwords, SSH private keys, or 2FA recovery codes in git repositories, chat transcripts, logs, environment dumps, or shell scripts.

---

## 1. Create a Separate GitHub Bot Account for Grok

Perform this in a **private/incognito browser window** (phone or desktop) so you stay signed in to `code-war1` in your main browser:

1. **Use a dedicated email address** for the bot (for example, a dedicated mailbox or alias you control, separate from your personal `code-war1` email).
2. Go to [github.com/signup](https://github.com/signup) and create a new GitHub account (for example, `esichain-grok-bot` or another clearly labeled bot handle).
3. **Set a unique, high-entropy password** stored only in your password manager (never reused from `code-war1` or any other service).
4. **Enable Two-Factor Authentication (2FA)** on the bot account immediately:
   - Go to **Settings -> Password and authentication -> Enable two-factor authentication**.
   - Use an authenticator app (TOTP) or passkey stored in your password manager, and save the bot account's recovery codes offline in your password manager / encrypted backup.
5. Do **not** grant this bot account access to any other personal repositories, organizations, or billing settings.

---

## 2. Grant the Bot Account `Write` Access ONLY (Not Admin)

Switch back to your **Founder account (`code-war1`)**:

1. Open **`https://github.com/code-war1/esichain/settings/access`** (on phone: repo -> **Settings** -> **Collaborators**).
2. Click **Add people** and enter the new bot username (e.g., `esichain-grok-bot`).
3. Select the role **Write** — **explicitly NOT Admin and NOT Maintain**.
   - For a personal repository, collaborators added via **Collaborators** receive **Write** access by default (never transfer repository ownership or add the bot as an organization owner/admin).
   - If `code-war1/esichain` is later moved into a GitHub Organization, assign the bot the explicit **Write** role (never **Maintain** or **Admin**).
4. Sign in to the bot account (or open the invitation email) and **accept the collaborator invitation**.

### What `Write` Access Allows vs. Blocks
| Action | Bot Account (`Write`) | Founder Account (`Admin`) |
| --- | --- | --- |
| Push feature/fix branches | Allowed | Allowed |
| Open, comment on, and update PRs | Allowed | Allowed |
| Push directly to protected `main` | **Blocked** | Blocked by branch protection |
| Merge PRs into protected `main` (when review/approval required) | **Blocked** | Allowed (Founder approves & merges) |
| Change branch protection, webhooks, secrets, or collaborators | **Blocked** | Allowed |
| Delete or transfer the repository | **Blocked** | Allowed |

---

## 3. Issue a Scoped Fine-Grained Personal Access Token (PAT)

Sign in to the **new bot account** (not `code-war1`):

1. Open **Settings -> Developer settings -> Personal access tokens -> Fine-grained tokens** (`https://github.com/settings/personal-access-tokens/new`).
2. Fill in:
   - **Token name:** `esichain-bot-push-YYYY-MM` (include month/year for easy rotation).
   - **Expiration:** **30 days** or **90 days** (short-lived; never "No expiration").
   - **Resource owner:** The bot account (or `code-war1` if granting org-scoped access; verify `code-war1/esichain` appears under **Only select repositories**).
   - **Repository access:** Choose **Only select repositories** -> select **`code-war1/esichain` ONLY**.
3. Under **Repository permissions**, grant the **minimum required permissions**:
   - **Contents:** `Read and write` (pushing branches and commits)
   - **Pull requests:** `Read and write` (opening and updating PRs)
   - **Metadata:** `Read-only` (selected automatically)
   - **Workflows:** `Read and write` **ONLY if** the bot needs to edit `.github/workflows/*`; otherwise leave as `No access` so only the Founder can alter CI workflows.
   - Leave **Administration**, **Actions secrets**, **Environments**, **Deployments**, and all **Account permissions** set to **No access**.
4. Click **Generate token** and copy it once into a secure channel/secret vault for bot setup. Never paste it into git, issues, PRs, or scripts.

### Token Rotation Schedule
- Rotate the fine-grained PAT every **60–90 days** (or immediately if a bot environment is rebuilt, shared, or suspected compromised).
- Revoke the previous PAT immediately after verifying the new one works.

---

## 4. Lock Down the Founder Account (`code-war1`) with Passkey / Hardware 2FA

Sign in to your **Founder account (`code-war1`)**:

1. Open **Settings -> Password and authentication** (`https://github.com/settings/security`).
2. **Turn on Two-Factor Authentication (2FA)** if not already active (start with an authenticator app as backup if prompted).
3. **Register a Passkey or Hardware Security Key (FIDO2/WebAuthn):**
   - Under **Passkeys**, click **Add a passkey** (e.g., iCloud Keychain / Google Password Manager / phone biometrics backed by device hardware) **AND/OR**
   - Under **Two-factor methods -> Security keys**, click **Register new security key** and tap a physical FIDO2 key (e.g., YubiKey 5 Series / Security Key NFC).
   - Best practice: register **at least two** FIDO2 keys or passkeys (one primary + one offline backup stored securely in a separate physical location).
4. **Save GitHub Recovery Codes Offline:**
   - Download or write down the 16 recovery codes and store them offline (encrypted vault or locked physical safe). Never save them in cloud notes, email drafts, or git.
5. **Verify Branch Protection on `main`** (`https://github.com/code-war1/esichain/settings/branches`):
   - Require a pull request before merging (no direct pushes to `main`).
   - Require status checks to pass before merging — all 4 required checks enabled:
     1. `Build, test, and security checks`
     2. `Check shell scripts`
     3. `Check the Node apps`
     4. `Automated live x/upgrade tests (L18 & L20)`
   - Require branches to be up to date before merging.
   - Keep **Do not allow bypassing the above settings** enabled (or restrict bypass strictly to the Founder's Admin account).
   - Restrict force-pushes and branch deletion on `main`.

---

## 5. Cutover Procedure (Switch Grok to the Bot Account)

Once Steps 1–4 are complete:

1. **Founder confirms** the bot account username and provides the bot account's scoped fine-grained PAT to the bot runtime via its secure credential/vault mechanism (never committed to the repo).
2. **Configure the bot's git/CLI auth** to authenticate strictly as the bot account:
   - Log out any previous `code-war1` session in `gh auth logout`.
   - Log in with the bot account's scoped PAT (`gh auth login --with-token`) and verify `gh auth status` shows **only** the bot username (never `code-war1`).
   - Set git commit author/committer identity to the bot account's name and GitHub noreply email.
3. **Test with a harmless branch push** (verify pushing a non-`main` branch succeeds and direct push to `main` is rejected).
4. **Revoke the old `code-war1` credential:**
   - On `code-war1` -> **Settings -> Developer settings -> Personal access tokens** and **Settings -> Applications -> Authorized OAuth Apps / SSH and GPG keys**, revoke any token, SSH key, or app authorization previously used by the bot environment.
5. **Ongoing Policy:** After Founder confirmation, Grok pushes **only** with the dedicated bot account. Any attempt to push using `code-war1` is a security violation and must stop immediately.

---

## 6. Hard Security Rules (Non-Negotiable)

- **Zero secrets in git:** Never commit PATs, SSH keys, passwords, `.env` files, or recovery codes.
- **Zero secrets in chats or logs:** Never echo tokens in shell commands (`set +x`), CI logs, PR descriptions, or chat replies.
- **Least privilege by default:** The bot never receives Admin/Maintain rights, never merges into `main`, and never edits branch protection.
- **Founder holds the keys:** Only the Founder (`code-war1`, protected by passkey/hardware 2FA) merges PRs into `main`, approves releases, and manages repository access.
