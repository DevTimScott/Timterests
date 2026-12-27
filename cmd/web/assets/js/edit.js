// A page missing from htmx's history is loaded whole, so Back never shows one from the other view.
htmx.config.refreshOnHistoryMiss = true;

// hasCookie reports whether a cookie that scripts can read is set.
function hasCookie(name) {
    return document.cookie.split('; ').some(cookie => cookie.startsWith(name + '='));
}

// showAdminControls reveals the header switch to a signed-in admin and, unless they are viewing the
// site as a visitor, the Edit and New buttons and the list with drafts. The server still checks every request.
function showAdminControls() {
    if (!hasCookie('signed_in')) return;

    const visitor = hasCookie('view_as_visitor');
    document.querySelectorAll('.visitor-switch').forEach(button => {
        button.hidden = false;
        button.setAttribute('aria-checked', visitor);
    });
    if (visitor) return;

    document.querySelectorAll('.edit-button').forEach(button => button.hidden = false);
    showDrafts();
}

// toggleVisitorView switches between the admin's and the visitor's view, and loads the page again.
function toggleVisitorView() {
    const form = unsavedForm();
    if (form && !confirm('Leave without saving your changes?')) return;
    if (form) delete form.dataset.changed;

    document.cookie = hasCookie('view_as_visitor')
        ? 'view_as_visitor=; path=/; max-age=0'
        : 'view_as_visitor=true; path=/; secure; samesite=lax';
    localStorage.removeItem('htmx-history-cache');

    const url = new URL(location.href);
    url.searchParams.delete('show');
    history.replaceState(history.state, '', url);
    location.reload();
}

// showDrafts swaps a public list for the one with drafts, which only the server can send to an admin.
function showDrafts() {
    const filter = document.querySelector('#drafts-filter:disabled');
    if (!filter) return;

    filter.disabled = false;

    const url = new URL(location.href);
    if (!url.searchParams.get('show')) url.searchParams.set('show', filter.value);
    htmx.ajax('GET', url.pathname + url.search, { target: '#main-content', select: '#main-content', swap: 'outerHTML' });
}

// showSaveError tells the editor why its save failed, leaving the text in place.
function showSaveError(form, event) {
    const taken = event.detail.xhr.status === 409;
    form.querySelectorAll('.edit-error').forEach(message => {
        message.hidden = message.classList.contains('name-taken') !== taken;
    });
}

// unsavedForm returns the open editor when it has changes that aren't saved.
function unsavedForm() {
    return document.querySelector('.edit-form[data-changed]');
}

window.addEventListener('pageshow', function (event) {
    const button = document.querySelector('.visitor-switch');
    if (event.persisted && button?.getAttribute('aria-checked') !== String(hasCookie('view_as_visitor'))) {
        location.reload();

        return;
    }

    showAdminControls();
});
document.addEventListener('htmx:load', showAdminControls);

document.addEventListener('click', function (event) {
    if (event.target.closest('.visitor-switch')) toggleVisitorView();
});

document.addEventListener('input', function (event) {
    const form = event.target.closest('.edit-form');
    if (form) form.dataset.changed = 'true';
});

// Ask before Cancel or a link throws unsaved changes away.
document.addEventListener('htmx:beforeRequest', function (event) {
    const form = unsavedForm();
    if (form && event.detail.elt !== form && !confirm('Leave without saving your changes?')) {
        event.preventDefault();
    }
});

window.addEventListener('beforeunload', function (event) {
    if (unsavedForm()) event.preventDefault();
});
