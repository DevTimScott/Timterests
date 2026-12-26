function handleViewChange(button) {
    button.parentElement.querySelectorAll('.view-btn').forEach(e => {
        e.classList.remove('active');
        e.setAttribute('aria-pressed', 'false');
    });
    button.classList.add('active');
    button.setAttribute('aria-pressed', 'true');
    button.parentElement.querySelector("[name='design']").setAttribute('value', button.dataset.design);
}

// The mobile menu is a CSS-only checkbox toggle. Mirror its state in
// aria-expanded so assistive tech announces it, and let Escape close it.
let navKeydownHandler = null;

function initNavToggle() {
    const toggle = document.getElementById('nav-toggle');
    if (!toggle) return;

    const syncExpanded = function () {
        toggle.setAttribute('aria-expanded', toggle.checked ? 'true' : 'false');
    };

    syncExpanded();
    toggle.onchange = syncExpanded;

    if (navKeydownHandler) {
        document.removeEventListener('keydown', navKeydownHandler);
    }

    navKeydownHandler = function (event) {
        if (event.key !== 'Escape' || !toggle.checked) return;
        toggle.checked = false;
        syncExpanded();
        toggle.focus();
    };

    document.addEventListener('keydown', navKeydownHandler);
}

document.addEventListener('DOMContentLoaded', initNavToggle);
window.addEventListener('pageshow', initNavToggle);
document.addEventListener('htmx:afterSwap', initNavToggle);

// Leave filters set to All out of the address.
document.addEventListener('htmx:configRequest', function (event) {
    if (!event.target.matches('.note-filters')) return;

    const parameters = event.detail.parameters;
    Object.keys(parameters).forEach(name => {
        if (parameters[name] === '') delete parameters[name];
    });
});
