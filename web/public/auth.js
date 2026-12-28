(() => {
  const form = document.getElementById("auth-form");
  if (!form) return;
  const setup = document.body.dataset.setup === "true";
  const password = document.getElementById("password");
  const confirmInput = document.getElementById("password-confirm");
  const errorBox = document.getElementById("auth-error");
  const submit = document.getElementById("auth-submit");
  const defaultLabel = submit.textContent;
  submit.disabled = false;

  const showError = (message) => {
    errorBox.textContent = message;
    errorBox.hidden = false;
  };

  const clearError = () => {
    errorBox.textContent = "";
    errorBox.hidden = true;
  };

  form.addEventListener("submit", async (event) => {
    event.preventDefault();
    clearError();
    const value = password.value;
    if (value.length < 10) {
      showError("Use at least 10 characters for your password.");
      password.focus();
      return;
    }
    if (setup && confirmInput && value !== confirmInput.value) {
      showError("The passwords do not match.");
      confirmInput.focus();
      return;
    }
    submit.disabled = true;
    submit.textContent = setup ? "Saving…" : "Signing in…";
    try {
      const response = await fetch(setup ? "/api/auth/setup" : "/api/auth/login", {
        method: "POST",
        headers: { "Content-Type": "application/json", Accept: "application/json" },
        body: JSON.stringify({ password: value }),
      });
      let payload = null;
      try {
        payload = await response.json();
      } catch {
        // handled by status below
      }
      if (!response.ok) {
        const message =
          payload && typeof payload.error === "string" && payload.error
            ? payload.error
            : `Request failed (${response.status}).`;
        showError(message);
        submit.disabled = false;
        submit.textContent = defaultLabel;
        password.focus();
        return;
      }
      window.location.reload();
    } catch {
      showError("Cannot reach the Homeward server. Check that it is still running.");
      submit.disabled = false;
      submit.textContent = defaultLabel;
    }
  });
})();
