# Repository & Account Security Guide (G8)

**Audience:** Founder (`code-war1`), usable from **phone or desktop**.  
**Purpose:** Eliminate the single point of failure where an automation bot pushes using the Founder's personal GitHub account. Going forward, the Founder's personal account (`code-war1`) is protected with hardware-backed 2FA / passkey and retains sole Admin/merge authority, while Grok pushes branches and opens pull requests through a **separate, least-privilege GitHub bot account** with **Write** access only.

> **Hard Security Rule:** NEVER paste a Personal Access Token (PAT), password, SSH private key, or 2FA recovery code into any AI chat, git repository, issue, pull request, log, or shell script. Connect Grok to GitHub using its **OAuth / GitHub App integration while signed in as the bot account**.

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
| Merge PRs into protected `main` (with Require approvals = 1) | **Blocked** (cannot self-approve) | Allowed (Founder approves & merges) |
| Change branch protection, webhooks, secrets, or collaborators | **Blocked** | Allowed |
| Delete or transfer the repository | **Blocked** | Allowed |

---

## 3. Connect Grok's GitHub Integration While Signed In as the Bot Account

> **NEVER paste a Personal Access Token (PAT) or any token into any AI chat.** Do not create a PAT to share in chat or messages. Always connect through Grok's official GitHub OAuth / app connection flow.

1. **Disconnect any existing `code-war1` GitHub connection** in Grok's app settings / connectors (if currently linked to `code-war1`).
2. Open a **private/incognito browser window** (or ensure your browser's active GitHub session is signed in **only** as the new bot account, e.g., `esichain-grok-bot`, and **not** `code-war1`).
3. Start Grok's **GitHub integration (OAuth / GitHub App connection)** flow from Grok's settings/connectors UI.
4. When GitHub prompts you to authorize the integration, **verify the signed-in account in the top-right corner is the bot account** (never `code-war1`), and restrict repository access to **`code-war1/esichain` ONLY** if prompted.
5. Complete the OAuth / app authorization in the browser. No token is ever copied or pasted into chat.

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

---

## 5. Cutover Procedure (Switch Grok to the Bot Account)

Once Steps 1–4 are complete:

1. **Founder confirms** in chat that the bot account has accepted the `Write` collaborator invitation and that Grok's GitHub OAuth / app integration has been re-connected while signed in as the bot account (without pasting any token).
2. **Verify the bot's authenticated identity:**
   - Verify `gh auth status` / the active GitHub integration shows **only** the bot username (never `code-war1`).
   - Set git commit author/committer identity to the bot account's name and GitHub noreply email.
3. **Test with a harmless branch push** (verify pushing a non-`main` branch succeeds and direct push to `main` is rejected).
4. **Revoke the old `code-war1` authorization:**
   - On `code-war1` -> **Settings -> Applications -> Authorized OAuth Apps / Installed GitHub Apps** (and **Developer settings -> Personal access tokens** / **SSH and GPG keys** if any existed), revoke any authorization previously used by the bot environment.
5. **Ongoing Policy:** After Founder confirmation, Grok pushes **only** with the dedicated bot account. Any attempt to push using `code-war1` is a security violation and must stop immediately.

---

## 6. Final Step After Cutover: Require Approvals on `main` Branch Protection

Immediately after confirming the bot account cutover in Step 5, sign in as the **Founder (`code-war1`)** and tighten branch protection on `main` so a `Write` account **cannot merge its own pull request**:

1. Open **`https://github.com/code-war1/esichain/settings/branches`** and edit the protection rule for `main` (or the active ruleset targeting `main`).
2. Confirm **Require a pull request before merging** is enabled, and turn ON BOTH of the following settings:
   - **Require approvals:** set required approving reviews to **`1`**.
   - **Require approval of the most recent reviewable push:** **checked / enabled** (so any new commit pushed after approval dismisses/invalidates prior approval and requires fresh Founder review).
3. Confirm all **4 required status checks** remain enabled (with **Require branches to be up to date before merging**):
   1. `Build, test, and security checks`
   2. `Check shell scripts`
   3. `Check the Node apps`
   4. `Automated live x/upgrade tests (L18 & L20)`
4. Keep **Restrict force-pushes** and **Restrict branch deletion** enabled on `main`.
5. **Result:** The bot account (`Write`) can push branches and open/update PRs, but GitHub blocks it from approving or merging its own PR into `main`. Only the Founder (`code-war1`, protected by passkey/hardware 2FA) can approve and merge.

---

## 7. Hard Security Rules (Non-Negotiable)

- **Zero tokens in AI chat:** NEVER paste a Personal Access Token (PAT) or any secret/token into any AI chat; always use Grok's GitHub OAuth / app connection while signed in as the bot account.
- **Zero secrets in git or logs:** Never commit PATs, SSH keys, passwords, `.env` files, or recovery codes, and never echo credentials in shell commands, CI logs, or PR descriptions.
- **Least privilege by default:** The bot never receives Admin/Maintain rights, never merges into `main`, and never edits branch protection.
- **Founder holds the keys:** Only the Founder (`code-war1`, protected by passkey/hardware 2FA) approves and merges PRs into `main`, approves releases, and manages repository access.

Bot cutover verified on 2026-12-20: pushes and pull requests come from esichaingrokbot-alt.
