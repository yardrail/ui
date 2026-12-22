// <yr-resource-picker> — combobox behavior for ui.ResourcePicker. The
// server renders every part (trigger, hidden value input, search box,
// results list, manual-entry form); this element only wires them up:
//   - trigger toggles the panel; outside click and Escape close it
//   - Arrow keys move the active option, Enter picks it
//   - picking writes the hidden input, updates the trigger, and fires a
//     bubbling `change` on the hidden input
//   - with no hx-get on the search box, typing filters the options locally;
//     with one, htmx swaps server results into the list and this element
//     re-marks the selected option after each swap
//   - "Paste a link or ID" submits the pasted text as the value
export class YrResourcePicker extends HTMLElement {
  private trigger!: HTMLButtonElement;
  private value!: HTMLInputElement;
  private panel!: HTMLElement;
  private search!: HTMLInputElement;
  private results!: HTMLElement;
  private clear: HTMLButtonElement | null = null;
  private manualToggle: HTMLButtonElement | null = null;
  private manualForm: HTMLElement | null = null;
  private manualInput: HTMLInputElement | null = null;
  private manualUse: HTMLButtonElement | null = null;
  private emptyMessage: HTMLLIElement | null = null;

  connectedCallback() {
    const trigger = this.querySelector<HTMLButtonElement>(
      '.yr-resource-picker-trigger',
    );
    const value = this.querySelector<HTMLInputElement>('input[type="hidden"]');
    const panel = this.querySelector<HTMLElement>('.yr-resource-picker-panel');
    const search = this.querySelector<HTMLInputElement>(
      '.yr-resource-picker-search-input',
    );
    const results = this.querySelector<HTMLElement>(
      '.yr-resource-picker-results',
    );
    if (!trigger || !value || !panel || !search || !results) return;

    this.trigger = trigger;
    this.value = value;
    this.panel = panel;
    this.search = search;
    this.results = results;
    this.clear = this.querySelector('.yr-resource-picker-clear');
    this.manualToggle = this.querySelector('.yr-resource-picker-manual-toggle');
    this.manualForm = this.querySelector('.yr-resource-picker-manual-form');
    this.manualInput = this.querySelector('.yr-resource-picker-manual-input');
    this.manualUse = this.querySelector('.yr-resource-picker-manual-use');

    this.trigger.addEventListener('click', this.handleTriggerClick);
    this.search.addEventListener('input', this.handleSearchInput);
    this.search.addEventListener('keydown', this.handleSearchKeydown);
    this.results.addEventListener('click', this.handleResultsClick);
    this.results.addEventListener('mousemove', this.handleResultsHover);
    this.clear?.addEventListener('click', this.handleClear);
    this.manualToggle?.addEventListener('click', this.handleManualToggle);
    this.manualUse?.addEventListener('click', this.handleManualUse);
    this.manualInput?.addEventListener('keydown', this.handleManualKeydown);
    this.addEventListener('htmx:afterSettle', this.handleSwap);
    document.addEventListener('click', this.handleDocumentClick);
    this.addEventListener('keydown', this.handleKeydown);
  }

  disconnectedCallback() {
    document.removeEventListener('click', this.handleDocumentClick);
  }

  private get isOpen() {
    return this.hasAttribute('open');
  }

  private open() {
    this.setAttribute('open', '');
    this.panel.hidden = false;
    this.trigger.setAttribute('aria-expanded', 'true');
    this.markSelected();
    this.search.focus();
  }

  private close(returnFocus = false) {
    if (!this.isOpen) return;
    this.removeAttribute('open');
    this.panel.hidden = true;
    this.trigger.setAttribute('aria-expanded', 'false');
    this.setActive(null);
    this.showManual(false);
    if (returnFocus) this.trigger.focus();
  }

  private options(): HTMLElement[] {
    return Array.from(
      this.results.querySelectorAll<HTMLElement>(
        '.yr-resource-option:not([hidden])',
      ),
    );
  }

  private allOptions(): HTMLElement[] {
    return Array.from(
      this.results.querySelectorAll<HTMLElement>('.yr-resource-option'),
    );
  }

  private activeOption(): HTMLElement | null {
    return this.results.querySelector<HTMLElement>(
      '.yr-resource-option[data-active]',
    );
  }

  private setActive(option: HTMLElement | null) {
    this.activeOption()?.removeAttribute('data-active');
    if (!option) {
      this.search.removeAttribute('aria-activedescendant');
      return;
    }
    if (!option.id)
      option.id = `${this.trigger.id}-opt-${Math.random().toString(36).slice(2, 8)}`;
    option.setAttribute('data-active', '');
    option.scrollIntoView({ block: 'nearest' });
    this.search.setAttribute('aria-activedescendant', option.id);
  }

  private moveActive(step: number) {
    const options = this.options();
    if (options.length === 0) return;
    const current = this.activeOption();
    const index = current ? options.indexOf(current) : -1;
    const next = (index + step + options.length) % options.length;
    this.setActive(options[next] ?? null);
  }

  private markSelected() {
    for (const option of this.allOptions()) {
      option.setAttribute(
        'aria-selected',
        String(option.dataset.value === this.value.value),
      );
    }
  }

  private pick(id: string, title: string, path: string) {
    this.value.value = id;
    const display = this.trigger.querySelector<HTMLElement>(
      '.yr-resource-picker-value',
    );
    const placeholder = this.trigger.querySelector<HTMLElement>(
      '.yr-resource-picker-placeholder',
    );
    const titleEl = this.trigger.querySelector<HTMLElement>(
      '.yr-resource-picker-title',
    );
    const pathEl = this.trigger.querySelector<HTMLElement>(
      '.yr-resource-picker-path',
    );
    if (titleEl) titleEl.textContent = title;
    if (pathEl) pathEl.textContent = path;
    if (display) display.hidden = id === '';
    if (placeholder) placeholder.hidden = id !== '';
    if (this.clear) this.clear.hidden = id === '';
    this.markSelected();
    this.value.dispatchEvent(new Event('change', { bubbles: true }));
    this.dispatchEvent(
      new CustomEvent('yr-resource-picker:change', {
        bubbles: true,
        detail: { id, title, path },
      }),
    );
  }

  private pickOption(option: HTMLElement) {
    this.pick(
      option.dataset.value ?? '',
      option.dataset.title ?? '',
      option.dataset.path ?? '',
    );
    this.close(true);
  }

  // Local filtering, used only when the search box has no htmx endpoint.
  private filter(query: string) {
    const q = query.trim().toLowerCase();
    let shown = 0;
    for (const option of this.allOptions()) {
      const haystack =
        `${option.dataset.title ?? ''} ${option.dataset.path ?? ''}`.toLowerCase();
      const match = q === '' || haystack.includes(q);
      option.hidden = !match;
      if (match) shown++;
    }
    if (shown === 0 && q !== '') {
      if (!this.emptyMessage) {
        this.emptyMessage = document.createElement('li');
        this.emptyMessage.className = 'yr-resource-picker-message';
        this.emptyMessage.setAttribute('role', 'presentation');
      }
      this.emptyMessage.textContent = `No results for “${query.trim()}”`;
      this.results.append(this.emptyMessage);
    } else {
      this.emptyMessage?.remove();
    }
    this.setActive(null);
  }

  private showManual(show: boolean) {
    if (!this.manualToggle || !this.manualForm) return;
    this.manualToggle.hidden = show;
    this.manualForm.hidden = !show;
    if (show) this.manualInput?.focus();
    else if (this.manualInput) this.manualInput.value = '';
  }

  private useManual() {
    const text = this.manualInput?.value.trim() ?? '';
    if (text === '') return;
    this.pick(text, text, 'Entered manually');
    this.close(true);
  }

  private handleTriggerClick = (event: Event) => {
    event.stopPropagation();
    if (this.isOpen) this.close();
    else this.open();
  };

  private handleSearchInput = () => {
    if (!this.search.hasAttribute('hx-get')) this.filter(this.search.value);
  };

  private handleSearchKeydown = (event: KeyboardEvent) => {
    switch (event.key) {
      case 'ArrowDown':
        event.preventDefault();
        this.moveActive(1);
        break;
      case 'ArrowUp':
        event.preventDefault();
        this.moveActive(-1);
        break;
      case 'Enter': {
        // Never submit the surrounding form from the search box.
        event.preventDefault();
        const active = this.activeOption() ?? this.options()[0];
        if (active) this.pickOption(active);
        break;
      }
    }
  };

  private handleResultsClick = (event: Event) => {
    const option = (event.target as Element).closest<HTMLElement>(
      '.yr-resource-option',
    );
    if (option) this.pickOption(option);
  };

  private handleResultsHover = (event: Event) => {
    const option = (event.target as Element).closest<HTMLElement>(
      '.yr-resource-option',
    );
    if (option && !option.hasAttribute('data-active')) this.setActive(option);
  };

  private handleClear = (event: Event) => {
    event.stopPropagation();
    this.pick('', '', '');
    this.trigger.focus();
  };

  private handleManualToggle = () => this.showManual(true);

  private handleManualUse = () => this.useManual();

  private handleManualKeydown = (event: KeyboardEvent) => {
    if (event.key === 'Enter') {
      event.preventDefault();
      this.useManual();
    }
  };

  private handleSwap = () => {
    this.markSelected();
    this.setActive(null);
  };

  private handleDocumentClick = (event: Event) => {
    if (this.isOpen && !this.contains(event.target as Node)) this.close();
  };

  private handleKeydown = (event: KeyboardEvent) => {
    if (event.key === 'Escape' && this.isOpen) {
      event.stopPropagation();
      this.close(true);
    }
  };
}

customElements.define('yr-resource-picker', YrResourcePicker);
