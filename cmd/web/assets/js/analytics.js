// consentBanner returns the cookie banner, which also carries the Google Analytics ID.
function consentBanner() {
    return document.querySelector('.consent-banner');
}

// hasConsent reports whether the visitor allowed analytics cookies. A signed-in admin is never counted.
function hasConsent() {
    return !hasCookie('signed_in') && document.cookie.split('; ').includes('analytics_consent=yes');
}

// gtag queues a Google Analytics command. Google's script reads the arguments object, so it can't be an array.
function gtag() {
    window.dataLayer = window.dataLayer || [];
    window.dataLayer.push(arguments);
}

// startAnalytics loads Google Analytics, once per full page load, and reports whether it did. Loading it also
// counts the page being shown. Google ignores options given to config, so they are set first.
function startAnalytics(id) {
    window['ga-disable-' + id] = false;
    if (document.querySelector('#google-analytics')) return false;

    const script = document.createElement('script');
    script.id = 'google-analytics';
    script.async = true;
    script.src = 'https://www.googletagmanager.com/gtag/js?id=' + encodeURIComponent(id);
    document.head.append(script);

    gtag('set', { allow_google_signals: false, allow_ad_personalization_signals: false });
    gtag('js', new Date());
    gtag('config', id);

    return true;
}

// stopAnalytics turns Google Analytics off and removes its cookies, which it sets for the whole domain.
function stopAnalytics(id) {
    const domain = location.hostname.split('.').slice(-2).join('.');
    window['ga-disable-' + id] = true;
    document.cookie.split('; ').map(cookie => cookie.split('=')[0]).filter(name => name.startsWith('_ga')).forEach(name => {
        document.cookie = name + '=; path=/; max-age=0; domain=' + domain;
    });
}

// countPage records the page being shown, once per address. Google counts the first page itself, and this sends
// the ones htmx opens after it, once their title is in place.
function countPage() {
    const page = location.origin + location.pathname + location.search;
    if (!hasConsent() || page === window.countedPage) return;

    if (!startAnalytics(consentBanner().dataset.analyticsId)) {
        gtag('event', 'page_view', {
            page_title: document.title,
            page_location: page,
            page_referrer: window.countedPage || document.referrer,
        });
    }
    window.countedPage = page;
}

// updateAnalytics asks a visitor who hasn't answered yet, and counts the page for one who said yes.
function updateAnalytics() {
    consentBanner().hidden = hasCookie('signed_in') || hasCookie('analytics_consent');
    countPage();
}

// answerConsent remembers the visitor's answer for a year and acts on it.
function answerConsent(answer) {
    document.cookie = 'analytics_consent=' + answer + '; path=/; max-age=31536000; secure; samesite=lax';
    if (answer === 'no') {
        stopAnalytics(consentBanner().dataset.analyticsId);
        window.countedPage = undefined;
    }
    updateAnalytics();
}

window.addEventListener('pageshow', updateAnalytics);
document.addEventListener('htmx:afterSettle', updateAnalytics);
document.addEventListener('htmx:historyRestore', updateAnalytics);

document.addEventListener('click', function (event) {
    const answer = event.target.closest('[data-consent]');
    if (answer) answerConsent(answer.dataset.consent);

    if (event.target.closest('.consent-open')) {
        consentBanner().hidden = false;
        consentBanner().querySelector('button').focus();
    }
});
