document.addEventListener("alpine:init", () => {
  Alpine.data("agendaPanel", () => ({
    tab: "pending",
    modalOpen: false,
    openMenuId: 0,
    editingId: 0,
    form: {
      title: "",
      description: "",
      date: "",
    },

    get formDateISO() {
      const raw = (this.form && this.form.date) || "";
      const match = /^(\d{2})\/(\d{2})\/(\d{4})$/.exec(raw.trim());
      if (!match) return "";

      const day = Number(match[1]);
      const month = Number(match[2]);
      const year = Number(match[3]);
      const date = new Date(year, month - 1, day);

      if (
        date.getFullYear() !== year ||
        date.getMonth() !== month - 1 ||
        date.getDate() !== day
      ) {
        return "";
      }

      return `${match[3]}-${match[2]}-${match[1]}`;
    },

    onDateInput(event) {
      const digits = event.target.value.replace(/\D/g, "").slice(0, 8);
      let value = digits;

      if (digits.length > 4) {
        value = `${digits.slice(0, 2)}/${digits.slice(2, 4)}/${digits.slice(4)}`;
      } else if (digits.length > 2) {
        value = `${digits.slice(0, 2)}/${digits.slice(2)}`;
      }

      this.form.date = value;
      event.target.value = value;
      event.target.setCustomValidity(
        this.formDateISO ? "" : "Fecha inválida. Usá dd/mm/yyyy.",
      );
    },

    onDatePickerChange(event) {
      this.form.date = this.isoToDisplay(event.target.value || "");
      const dateInput = this.$refs.agendaDate;
      if (dateInput) dateInput.setCustomValidity("");
    },

    openDatePicker() {
      const picker = this.$refs.agendaDatePicker;
      if (!picker) return;

      picker.value = this.formDateISO || "";

      if (typeof picker.showPicker === "function") {
        try {
          picker.showPicker();
          return;
        } catch (error) {
          // Fall through to focus/click for browsers without showPicker.
        }
      }

      picker.focus();
      picker.click();
    },

    openCreate() {
      this.editingId = 0;
      this.openMenuId = 0;
      this.form = { title: "", description: "", date: "" };
      this.modalOpen = true;
      this.focusTitle();
    },

    openEdit(element) {
      this.openMenuId = 0;
      this.editingId = Number(element.dataset.eventId || 0);
      this.form = {
        title: element.dataset.eventTitle || "",
        description: element.dataset.eventDescription || "",
        date: this.isoToDisplay(element.dataset.eventDate || ""),
      };
      this.modalOpen = true;
      this.focusTitle();
    },

    isoToDisplay(value) {
      const parts = value.split("-");
      if (parts.length !== 3) return "";
      return `${parts[2]}/${parts[1]}/${parts[0]}`;
    },

    closeModal() {
      this.modalOpen = false;
    },

    showInCalendar(element) {
      const eventId = element.dataset.eventId;
      if (!eventId) return;

      this.openMenuId = 0;
      window.dispatchEvent(
        new CustomEvent("dashboard:show-view", {
          detail: { view: "calendario", examId: `agenda-${eventId}` },
        }),
      );
    },

    onChanged() {
      this.modalOpen = false;
      this.openMenuId = 0;
      this.editingId = 0;
      this.form = { title: "", description: "", date: "" };
    },

    focusEvent(event) {
      this.tab = event.completed ? "completed" : "pending";

      this.$nextTick(() => {
        const card = document.getElementById(`agenda-event-${event.id}`);
        if (!card) return;

        card.scrollIntoView({ behavior: "smooth", block: "center" });
        card.classList.add(
          "[outline:2px_solid_var(--color-primary-400)]",
          "outline-offset-1"
        );
        setTimeout(() => {
          card.classList.remove(
            "[outline:2px_solid_var(--color-primary-400)]",
            "outline-offset-1"
          );
        }, 2500);
      });
    },

    focusTitle() {
      this.$nextTick(() => {
        const dateInput = this.$refs.agendaDate;
        if (dateInput) dateInput.setCustomValidity("");
        const titleInput = this.$refs.agendaTitle;
        if (titleInput) titleInput.focus();
      });
    },
  }));
});
