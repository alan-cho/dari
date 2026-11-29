export function onInput(form: HTMLFormElement, field: HTMLInputElement, handle: (input: string) => void): void {
  form.addEventListener("submit", (event) => {
    event.preventDefault();
    const input = field.value.trim();
    field.value = "";
    if (input !== "") {
      handle(input);
    }
  });
}

export function setBusy(field: HTMLInputElement, busy: boolean): void {
  field.disabled = busy;
  if (!busy) {
    field.focus();
  }
}
