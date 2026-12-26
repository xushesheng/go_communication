/*
 * Language switch button.
 *
 * Rendered only in the top-level window: index.html / userIndex.html are iframe shells, so a
 * button inside every iframe would be duplicated. Switching reloads window.top, which forces the
 * shell AND all iframes to re-request with the new app_lang cookie - that is what keeps every
 * part of the page in a single language.
 *
 * No jQuery dependency: this runs on the login page before jQuery is loaded.
 */
(function (window, document) {
    'use strict';

    if (window.top !== window.self) {
        return;
    }

    function cookie(name) {
        var m = document.cookie.match(new RegExp('(^|;\\s*)' + name + '=([^;]*)'));
        return m ? decodeURIComponent(m[2]) : '';
    }

    function currentLang() {
        var m = /[?&]lang=([^&#]*)/.exec(window.location.search);
        if (m && m[1]) {
            return m[1];
        }
        var c = cookie('app_lang');
        return c || 'zh';
    }

    function mount() {
        var isEn = /^en/i.test(currentLang());
        var target = isEn ? 'zh' : 'en';
        var label = isEn ? '简体中文' : 'English';
        var tip = isEn ? 'Switch to Chinese' : '切换到英文';

        var style = document.createElement('style');
        style.type = 'text/css';
        style.textContent =
            '.i18n-switch-btn{position:fixed;right:18px;bottom:18px;z-index:9999;' +
            'padding:7px 15px;border-radius:999px;cursor:pointer;' +
            'background:linear-gradient(135deg,rgba(16,92,169,.92),rgba(17,48,97,.88));' +
            'border:1px solid rgba(120,190,255,.55);color:#eaf5ff;font-size:12px;' +
            'letter-spacing:.5px;box-shadow:0 4px 14px rgba(0,0,0,.28);}' +
            '.i18n-switch-btn:hover{background:linear-gradient(135deg,rgba(30,130,220,.95),rgba(20,60,120,.92));}';
        document.head.appendChild(style);

        var btn = document.createElement('button');
        btn.type = 'button';
        btn.className = 'i18n-switch-btn';
        btn.textContent = label;
        btn.title = tip;
        btn.setAttribute('aria-label', tip);

        btn.onclick = function () {
            var loc = window.location;
            var kept = [];
            var parts = loc.search.replace(/^\?/, '').split('&');
            for (var i = 0; i < parts.length; i++) {
                if (parts[i] && parts[i].indexOf('lang=') !== 0) {
                    kept.push(parts[i]);
                }
            }
            kept.push('lang=' + target);
            // Reload the top-level document so the shell and every iframe pick up the new cookie.
            window.top.location.href = loc.pathname + '?' + kept.join('&') + loc.hash;
        };

        document.body.appendChild(btn);
    }

    if (document.body) {
        mount();
    } else {
        document.addEventListener('DOMContentLoaded', mount);
    }
})(window, document);
