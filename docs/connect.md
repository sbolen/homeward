# Connecting Amazon Photos

Homeward connects with a signed-in browser session instead of your Amazon password. It needs three cookies for the marketplace that holds the library:

- `session-id`
- `ubid-main` on `amazon.com`, or `ubid-acb*` on other marketplaces (for example `ubid-acbuk` on `amazon.co.uk`)
- `at-main` on `amazon.com`, or `at-acb*` on other marketplaces (for example `at-acbuk` on `amazon.co.uk`)

The quickest built-in way to copy them is the browser's **Copy as cURL** action in developer tools. Paste that command into Homeward's **Amazon session** box and Homeward extracts the cookies from it. You can also paste the raw `Cookie` request header or a JSON cookie export. The same per-browser guide is available in the app's Connect dialog and on the website at [homeward.photos/docs/#connect](https://homeward.photos/docs/#connect).

> **Treat the copied text like a password.** It grants access to the whole Amazon account. Use a private browser window, paste it only into your own Homeward instance, never paste it into a chat, issue, or screenshot, and click **Disconnect** (or sign out of Amazon) when finished.

## Why not a bookmarklet or page script?

Amazon marks its `at-*` sign-in cookie as `HttpOnly`. Browsers hide `HttpOnly` cookies from JavaScript, so a bookmarklet, console snippet, or page script cannot read the full session. Developer tools can still see the request header that the browser sends to Amazon, and **Copy as cURL** captures that header in one action. A first-party Chrome and Firefox extension is on the roadmap ([#34](https://github.com/sbolen/homeward/issues/34)); until it ships, Copy as cURL is the quickest built-in option.

## Chrome, Edge, Brave, and Arc

1. Open a private or incognito window and sign in at `https://www.amazon.com/photos` (or the marketplace you use, such as `https://www.amazon.co.uk/photos`). Stay on the Photos page.
2. Press **Option+Command+I** on macOS or **Ctrl+Shift+I** on Windows/Linux to open Developer Tools.
3. Choose the **Network** tab, then reload the page.
4. In the request list, click any request to `www.amazon.com` (or your marketplace host). If the list is busy, type the host into the **Filter** box first.
5. Right-click the request and choose **Copy** → **Copy as cURL (bash)**. On Windows, **Copy as cURL (bash)** is preferred; the `cmd` variant is also accepted.
6. Paste the copied command into Homeward's **Amazon session** box and click **Connect**.

If you prefer to copy the header by hand, open the request's **Headers** tab, expand **Request Headers**, and copy the value next to **Cookie**.

## Firefox

1. Open a private window and sign in at `https://www.amazon.com/photos` (or your marketplace). Stay on the Photos page.
2. Press **Option+Command+E** on macOS or **Ctrl+Shift+E** on Windows/Linux to open the Network panel.
3. Reload the page.
4. Click any request to `www.amazon.com` (or your marketplace host). Use the **Filter URLs** box if the list is busy.
5. Right-click the request and choose **Copy** → **Copy as cURL**.
6. Paste the copied command into Homeward's **Amazon session** box and click **Connect**.

To copy the header by hand, open the request's **Headers** tab and copy the value of the **Cookie** request header.

## Safari

1. Turn on developer tools once: open **Safari** → **Settings** → **Advanced** and select **Show features for web developer tools**. In older Safari versions, select **Show Develop menu in menu bar** instead.
2. Open a private window and sign in at `https://www.amazon.com/photos` (or your marketplace). Stay on the Photos page.
3. Choose **Develop** → **Show Web Inspector** (**Option+Command+I**).
4. Open the **Network** tab and reload the page.
5. Select any request to `www.amazon.com` (or your marketplace host). Right-click the request and choose **Copy as cURL**. If that option is unavailable, copy the **Cookie** value from the Headers pane.
6. Paste the copied command into Homeward's **Amazon session** box and click **Connect**.

## Other accepted inputs

- **Cookie request header:** for example `session-id=…; ubid-main=…; at-main=…`. Any leading `Cookie:` label is accepted.
- **JSON cookie object:** `{"session-id":"…","ubid-main":"…","at-main":"…"}`.
- **Browser-extension JSON export:** an array of `{"name":"…","value":"…"}` cookie objects, such as the export produced by cookie manager extensions.
- **cURL commands:** Chrome, Firefox, Safari, and Chrome's Windows `cmd` format are accepted, including `-b`, `--cookie`, and `-H 'Cookie: …'` forms.

Homeward keeps only the three required cookies for the chosen marketplace, stores them in `<data>/session.json` with owner-only permissions (`0600`), and does not save anything unless its one-item access check passes.

## Troubleshooting

- **"This session is missing at-main" (or the regional name):** the copied request belongs to a different marketplace, a CDN, or an account that is not signed in. Sign in at the selected marketplace and copy a request to its own host, such as `www.amazon.com`.
- **The request list is empty:** start the Network/Web Inspector panel, then reload the Photos page. DevTools only records requests made while it is open.
- **No "Copy as cURL" in the menu:** make sure you right-click the request row in the list, not a line in the Headers pane. Copy the **Cookie** request header value instead.
- **The session expired later:** open a fresh private window, sign in again, and copy a new request. Click **Reconnect** in Homeward and paste the fresh copy; saved files and the queue stay intact.
- **Mobile browser:** these developer-tool steps need a desktop browser. Sign in and copy the session on a computer, then paste it into Homeward.
