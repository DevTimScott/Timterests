// showEditButtons reveals the Edit and New buttons to a signed-in admin, and loads the list
// with drafts. The server still checks every request.
function showEditButtons() {
    if (!/(^|; )signed_in=/.test(document.cookie)) return;

    document.querySelectorAll('.edit-button').forEach(button => button.hidden = false);
    showDrafts();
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

window.addEventListener('pageshow', showEditButtons);
document.addEventListener('htmx:load', showEditButtons);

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
