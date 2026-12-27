(() => {
  const form = document.getElementById("setup-form");
  const error = document.getElementById("error");
  form.addEventListener(
    "invalid",
    () => {
      error.textContent =
        "Enter a username and confirm a password of at least 8 characters.";
    },
    true,
  );
  form.onsubmit = async (event) => {
    event.preventDefault();
    error.textContent = "";
    const password = form.elements.password.value;
    if (password !== form.elements.confirm.value) {
      error.textContent = "The passwords don’t match.";
      form.elements.confirm.focus();
      return;
    }
    const submit = event.submitter;
    submit.disabled = true;
    try {
      const res = await fetch("/setup", {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({
          username: form.elements.username.value.trim(),
          password,
        }),
      });
      if (!res.ok) {
        const data = await res.json().catch(() => null);
        throw new Error(
          data?.error || "Couldn’t create the account. Try again.",
        );
      }
      location.replace("/admin");
    } catch (err) {
      error.textContent = err.message;
      submit.disabled = false;
    }
  };
})();
