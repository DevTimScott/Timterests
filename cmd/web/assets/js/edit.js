// showEditButtons reveals the Edit button to a signed-in admin. The server still checks every request.
function showEditButtons() {
    if (!/(^|; )signed_in=/.test(document.cookie)) return;

    document.querySelectorAll('.edit-button').forEach(button => button.hidden = false);
}

// showSaveError tells the editor its save failed, leaving the text in place.
function showSaveError(form) {
    form.querySelector('.edit-error').hidden = false;
}

// unsavedForm returns the open editor when it has changes that aren't saved.
function unsavedForm() {
    return document.querySelector('.edit-form[data-changed]');
}

document.addEventListener('DOMContentLoaded', showEditButtons);
window.addEventListener('pageshow', showEditButtons);
document.addEventListener('htmx:afterSwap', showEditButtons);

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
