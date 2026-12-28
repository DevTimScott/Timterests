// encodeBody returns the exact bytes a request body sends and the Content-Type it implies.
async function encodeBody(body) {
    const request = new Request(location.origin, { method: 'POST', body: body ?? '' });
    return { bytes: await request.arrayBuffer(), type: request.headers.get('Content-Type') };
}

// sha256Hex returns the hex SHA-256 of bytes, which CloudFront needs as x-amz-content-sha256 on a POST or PUT.
async function sha256Hex(bytes) {
    const digest = await crypto.subtle.digest('SHA-256', bytes);
    return Array.from(new Uint8Array(digest), (b) => b.toString(16).padStart(2, '0')).join('');
}

// needsBodyHash reports whether a request with this method must carry the body hash.
function needsBodyHash(method) {
    return (method === 'POST' || method === 'PUT') && Boolean(window.crypto?.subtle);
}

// failRequest ends an unsent XHR with the given event, so htmx releases the element and reports it.
function failRequest(xhr, type) {
    xhr.dispatchEvent(new ProgressEvent(type));
    xhr.dispatchEvent(new ProgressEvent('loadend'));
}

// signXHRBodies makes every XMLHttpRequest, and so every htmx request, send its POST and PUT body hash.
function signXHRBodies() {
    const { open, send, abort } = XMLHttpRequest.prototype;

    XMLHttpRequest.prototype.open = function (method, ...rest) {
        this.bodyHashMethod = String(method).toUpperCase();
        this.bodyHashPending = false;
        return open.call(this, method, ...rest);
    };

    XMLHttpRequest.prototype.abort = function () {
        if (this.bodyHashPending) {
            this.bodyHashPending = false;
            failRequest(this, 'abort');
            return;
        }
        return abort.call(this);
    };

    XMLHttpRequest.prototype.send = function (body) {
        if (!needsBodyHash(this.bodyHashMethod)) {
            return send.call(this, body);
        }

        this.bodyHashPending = true;
        encodeBody(body)
            .then(async ({ bytes, type }) => {
                const hash = await sha256Hex(bytes);
                if (!this.bodyHashPending) {
                    return;
                }
                this.bodyHashPending = false;
                if (body instanceof FormData) {
                    this.setRequestHeader('Content-Type', type);
                }
                this.setRequestHeader('x-amz-content-sha256', hash);
                send.call(this, bytes);
            })
            .catch(() => {
                if (this.bodyHashPending) {
                    this.bodyHashPending = false;
                    failRequest(this, 'error');
                }
            });
    };
}

// showErrorPage replaces the page with an htmx request's error response, as a plain form post would.
function showErrorPage(event) {
    document.open();
    document.write(event.detail.xhr.responseText);
    document.close();
}

signXHRBodies();
