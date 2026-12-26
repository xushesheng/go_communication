/*
 * common.js —— 跨页面共享前端工具模块
 * 依赖：jQuery($)、layer（引入本文件前必须已加载）
 * 提供：postConfig / validateRange / showAckNackToast / trapFocus
 * 目的：消除各业务页逐字复制的 AJAX 提交、应答提示与校验逻辑。
 */
(function (window, $) {
    'use strict';

    // 统一的提交封装：成功提示后整页重载；失败/请求错误使用统一兜底文案。
    function postConfig(url, data) {
        $.ajax({
            type: 'POST',
            url: url,
            data: data,
            success: function (response) {
                if (response && response.success) {
                    layer.msg(response.message, {icon: 6, time: 1200});
                    return;
                }
                layer.msg(response && response.message ? response.message : I18N.t('operation_failed_please_try_again','操作失败，请重试'), {icon: 5, time: 2000});
            },
            error: function () {
                layer.msg(I18N.t('request_failed_please_try_again','请求失败，请重试'), {icon: 5, time: 2000});
            }
        });
    }

    // 通用数值范围校验：NaN / 越界时弹提示并返回 false。
    function validateRange(value, label, min, max) {
        if (isNaN(value)) {
            layer.msg(I18N.t('please_enter_2','请输入') + label, {icon: 0, time: 1500});
            return false;
        }
        if (value < min || value > max) {
            layer.msg(label + I18N.t('must_be_between','范围应为 ') + min + I18N.t('to',' 到 ') + max, {icon: 5, time: 2000});
            return false;
        }
        return true;
    }

    // 设备应答提示（已废弃）：原先读取页面 #mode / #head 的 title 属性播报 ACK/NACK，
    // 但该值只在页面渲染时写入、不会随应答实时更新，导致「必须刷新才弹窗」。
    // 现由 startAckNackPolling() 实时轮询 /ackStatus 统一负责，此处保留为空实现以兼容既有调用点。
    function showAckNackToast() {
        /* 实时 ACK/NACK 弹窗已改由轮询机制处理，见下方 startAckNackPolling */
    }

    // 模态焦点陷阱：Tab / Shift+Tab 在容器内循环；Esc 关闭由 layer 自身处理。
    // 返回 release() 函数，调用方在弹窗关闭时执行以归还焦点到触发元素。
    function trapFocus(container, returnFocusEl) {
        var focusable = container.find('a[href], button:not([disabled]), input:not([disabled]), select:not([disabled]), textarea:not([disabled]), [tabindex]:not([tabindex="-1"])');
        if (!focusable.length) {
            focusable = container;
        }
        var first = focusable.first();
        var last = focusable.last();
        if (first.length) {
            first.focus();
        }

        function onKey(e) {
            if (e.key === 'Tab' || e.keyCode === 9) {
                if (e.shiftKey && document.activeElement === first[0]) {
                    e.preventDefault();
                    last.focus();
                } else if (!e.shiftKey && document.activeElement === last[0]) {
                    e.preventDefault();
                    first.focus();
                }
            }
        }

        container.on('keydown.trap', onKey);
        return function release() {
            container.off('keydown.trap');
            if (returnFocusEl && returnFocusEl.length) {
                returnFocusEl.focus();
            }
        };
    }

    // 仅播报「未知数据」提示（用于 devMessage / userDevMessage 这类只有 head 校验的页面）。
    function showUnknownDataToast() {
        var head = parseInt($('#head').attr('title') || '0', 10);
        if (head !== 0) {
            layer.msg(I18N.t('unknown_data_received','接收到未知数据'), {icon: 0, time: 1500});
        }
    }

    // 暴露到全局，供各页内联脚本调用。
    window.postConfig = postConfig;
    window.validateRange = validateRange;
    window.showAckNackToast = showAckNackToast;
    window.showUnknownDataToast = showUnknownDataToast;
    window.trapFocus = trapFocus;
    window.startAckNackPolling = startAckNackPolling;
    window.startVersionPolling = startVersionPolling;

    // ACK/NACK 实时轮询：后端在收到应答时自增序列号，前端检测序列变化即弹窗，
    // 解决「必须刷新页面才能看到 ACK/NACK」的问题，且对管理员/用户各页统一生效。
    var _lastAckSeq = null;
    var _lastTimeoutSeq = null;

    function pollAckStatus() {
        $.ajax({
            type: 'GET',
            url: '/ackStatus',
            dataType: 'json',
            success: function (data) {
                if (!data || data.success === false) {
                    return;
                }
                if (_lastAckSeq === null) {
                    _lastAckSeq = data.seq;        // 首次只记录基线，不弹窗
                    _lastTimeoutSeq = data.timeoutSeq;
                    return;
                }
                if (data.seq !== _lastAckSeq) {
                    _lastAckSeq = data.seq;
                    var mode = data.frameMode;
                    if (mode === 0x30) {
                        layer.msg(I18N.t('positive_acknowledgement_ack_received','接收到肯定应答 ACK'), {icon: 6, time: 1500});
                    } else if (mode === 0x40) {
                        layer.msg(I18N.t('negative_acknowledgement_nack_received','接收到否定应答 NACK'), {icon: 5, time: 1800});
                    }
                }
                // 设置指令超时（ACK_TIMEOUT_MS 内未收到任何应答）：弹窗提示，不写盘、不记日志。
                if (data.timeoutSeq !== _lastTimeoutSeq) {
                    _lastTimeoutSeq = data.timeoutSeq;
                    layer.msg(data.timeoutTip || I18N.t('no_acknowledgement_received_before_timeout','设置指令超时未收到应答（设备可能离线或 ACK 迟到）'),
                            {icon: 5, time: 2500});
                }
            }
        });
    }

    function startAckNackPolling() {
        pollAckStatus();                  // 立即取一次基线
        setInterval(pollAckStatus, 1500); // 之后每 1.5s 检测是否有新应答
    }

    // 版本信息上报实时轮询：后端收到 0x10 版本上报时自增 versionSeq，
    // 前端检测序列变化即在「展示版本信息的页面」（如 equipmanage）弹窗提示并刷新显示。
    var _lastVersionSeq = null;

    function pollVersionStatus() {
        $.ajax({
            type: 'GET',
            url: '/versionStatus',
            dataType: 'json',
            success: function (data) {
                if (!data || data.success === false) {
                    return;
                }
                if (_lastVersionSeq === null) {
                    _lastVersionSeq = data.versionSeq; // 首次只记录基线，不弹窗
                    return;
                }
                if (data.versionSeq !== _lastVersionSeq) {
                    _lastVersionSeq = data.versionSeq;
                    // 仅在页面存在版本展示位时才提示+刷新，避免无关页面被弹窗打扰
                    if ($('#webVersion').length) {
                        layer.msg(I18N.t('version_information_report_received','接收到版本信息上报'), {icon: 6, time: 1500});
                        if ($('#webVersion').length) { $('#webVersion').text(data.webVersion); }
                        if ($('#mcVersion').length) { $('#mcVersion').text(data.mcVersion); }
                        if ($('#netVersion').length) { $('#netVersion').text(data.netVersion); }
                        if ($('#rfVersion').length) { $('#rfVersion').text(data.rfVersion); }
                        if ($('#basebandVersion').length) { $('#basebandVersion').text(data.basebandVersion); }
                    }
                }
            }
        });
    }

    function startVersionPolling() {
        pollVersionStatus();                 // 立即取一次基线
        setInterval(pollVersionStatus, 2000); // 之后每 2s 检测是否有新版本上报
    }

    // 所有加载本文件的页面自动开启 ACK/NACK 与版本上报轮询
    $(startAckNackPolling);
    $(startVersionPolling);
})(window, jQuery);
