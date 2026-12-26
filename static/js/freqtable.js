/*
 * freqtable.js —— 非自适应跳频「频表编辑」共享前端模块
 * 依赖：jQuery($)、layer（引入本文件前须已加载 common.js）；各页面须设置 window.FREQ_TABLE_PREFIX
 *       （管理员页 = '/systemconfigI18N.t('user_page','，普通用户页 = ')/userSettingsI18N.t('default','），默认 ')/systemconfig'。
 * 职责：频表台账的 列表/新增/编辑/删除/校验。弹窗内【不下发】频表，下发只走面板「发送频表设置」按钮(0x09)。
 * 增强：S2 编辑后自动刷新面板频表号下拉；S3 选中下拉项显示频点总数；S4 频表库为空时禁用发送按钮。
 */
(function (window, $) {
    'use strict';

    // 频表库缓存，供面板下拉框(S3)显示频点总数
    var _freqTablesCache = [];

    // 频点约束（与 FreqTableController 后端保持一致）
    var FREQ_MIN = 470, FREQ_MAX = 798, MAX_POINTS = 329;

    function apiBase() {
        return (window.FREQ_TABLE_PREFIX || '/systemconfig') + '/freqtable';
    }

    /* ------------------------- 面板下拉框（S2/S3/S4） ------------------------- */

    // 页面加载 && 弹窗编辑后调用：填充面板「频表号」下拉框，并联动 S3/S4
    function populateFreqTableSelect() {
        var $select = $('#notAdaHopTable');
        if (!$select.length) {
            return;
        }
        $.ajax({
            type: 'GET',
            url: apiBase() + '/list',
            dataType: 'json',
            success: function (list) {
                _freqTablesCache = list || [];
                $select.empty();
                if (!_freqTablesCache.length) {
                    $select.append(I18N.t('option_value_please_create_a_frequency_tab','<option value="">请先创建频表</option>'));
                    setSendBtnDisabled(true);
                    updatePointCountLabel();
                    return;
                }
                _freqTablesCache.forEach(function (t) {
                    $select.append('<option value="' + t.tableId + I18N.t('frequency_table_2','">频表 ') + t.tableId
                            + '（' + t.pointCount + I18N.t('frequency_dots_option',' 频点）</option>'));
                });
                // 若设备当前频表号在库中，自动选中（与页面渲染的 notAdaHopValue 对齐）
                if (window.currentNotAdaHopValue !== undefined) {
                    var cur = parseInt(window.currentNotAdaHopValue, 10);
                    if (!isNaN(cur) && _freqTablesCache.some(function (t) {
                        return t.tableId === cur;
                    })) {
                        $select.val(cur);
                    }
                }
                setSendBtnDisabled(false);
                updatePointCountLabel();
            },
            error: function () {
                // 拉取失败不改变现有下拉，避免误禁用发送按钮
            }
        });
    }

    function setSendBtnDisabled(disabled) {
        var $btn = $('#submitNonAdaptiveHopBtn');
        if ($btn.length) {
            $btn.prop('disabled', disabled);
        }
    }

    // S3：根据当前选中的频表号更新「频点总数」只读标签
    function updatePointCountLabel() {
        var $label = $('#notAdaHopPointCount');
        if (!$label.length) {
            return;
        }
        var id = parseInt($('#notAdaHopTable').val(), 10);
        var found = _freqTablesCache.filter(function (t) {
            return t.tableId === id;
        })[0];
        $label.text(found ? (I18N.t('total_frequency_dots_2','频点总数：') + found.pointCount) : '');
    }

    /* ------------------------- 弹窗：列表 ------------------------- */

    function openFreqTableEditor() {
        // 复位弹窗到列表视图
        $('#freqTableListArea').show();
        $('#freqTableEditArea').hide();
        loadFreqTables();
        layer.open({
            type: 1,
            title: I18N.t('frequency_table_editing','频表编辑'),
            area: ['760px', '600px'],
            content: $('#freqTableModal'),
            end: function () {
                // 关闭时还原隐藏块，并刷新面板下拉（S2），让面板与文件保持一致
                $('#freqTableModal').hide();
                populateFreqTableSelect();
            }
        });
    }

    function loadFreqTables() {
        $.ajax({
            type: 'GET',
            url: apiBase() + '/list',
            dataType: 'json',
            success: function (list) {
                _freqTablesCache = list || [];
                renderFreqTableList(_freqTablesCache);
            }
        });
    }

    function renderFreqTableList(list) {
        var $tbody = $('#freqTableList tbody');
        $tbody.empty();
        if (!list.length) {
            $tbody.append(I18N.t('tr_td_colspan_3_class_text_center_text_mut','<tr><td colspan="3" class="text-center text-muted">暂无频表，点击「新增频表」创建</td></tr>'));
            return;
        }
        list.forEach(function (t) {
            var tr = '<tr>'
                    + '<td>' + t.tableId + '</td>'
                    + '<td>' + t.pointCount + '</td>'
                    + '<td>'
                    + '<button type="button" class="btn btn-xs btn-primary" onclick="openFreqTableEdit(' + t.tableId + I18N.t('edit_button',')">编辑</button> ')
                    + '<button type="button" class="btn btn-xs btn-danger" onclick="deleteFreqTable(' + t.tableId + I18N.t('delete_button',')">删除</button>')
                    + '</td></tr>';
            $tbody.append(tr);
        });
    }

    /* ------------------------- 弹窗：编辑/新增 ------------------------- */

    function openFreqTableEdit(tableId) {
        $('#freqTableListArea').hide();
        $('#freqTableEditArea').show();
        $('#freqPointRows').empty();

        var editing = null;
        if (tableId !== null && tableId !== undefined) {
            editing = _freqTablesCache.filter(function (t) {
                return t.tableId === tableId;
            })[0];
        }
        if (editing) {
            // 编辑已有频表：频表编号作为身份标识，锁定不可改
            $('#ftTableId').val(editing.tableId).prop('readonly', true);
            (editing.points || []).forEach(function (p) {
                addFreqPointRow(p.pointId, p.frequency);
            });
        } else {
            // 新增频表：频表编号自动从 1 开始顺延（不手动输入）
            var nextId = 1;
            if (_freqTablesCache.length) {
                var maxId = _freqTablesCache.reduce(function (m, t) {
                    return t.tableId > m ? t.tableId : m;
                }, 0);
                nextId = maxId + 1;
            }
            $('#ftTableId').val(nextId).prop('readonly', true);
            // 预填一个频点（编号 1，频率待填），方便直接上手
            addFreqPointRow();
        }
        updateFreqPointCount();
    }

    function addFreqPointRow(pointId, freq) {
        var rows = $('#freqPointRows .freq-point-row');
        // 频点编号自动从 1 开始顺序编号，仅频率可手动编辑
        var autoId = (pointId !== undefined && pointId !== '') ? pointId : (rows.length + 1);
        var row = '<div class="freq-point-row" style="display:flex; gap:8px; margin-bottom:6px;">'
                + '<input type="number" class="form-control fp-point-id" value="' + autoId + '" readonly'
                + ' style="flex:1; background:#eee;" title="' + I18N.t('frequency_dot_no_auto_assigned_read_only','频点编号（自动编号，不可修改）') + '">'
                + '<input type="number" class="form-control fp-freq" min="470" max="798" placeholder="' + I18N.t('frequency_mhz','频率 MHz') + '" '
                + 'style="flex:1;" value="' + (freq === undefined ? '' : freq) + '">'
                + I18N.t('button_type_button_class_btn_btn_xs_btn_de','<button type="button" class="btn btn-xs btn-default" onclick="removeFreqPointRow(this)">删除</button>')
                + '</div>';
        $('#freqPointRows').append(row);
        updateFreqPointCount();
    }

    // 批量添加频点：按「起始频率 + 步进 + 频点数」自动追加 count 行，pointId 自动顺序编号
    function batchAddFreqPoints() {
        var start = parseFloat($('#batchStartFreq').val());
        var step  = parseFloat($('#batchStep').val());
        var count = parseFloat($('#batchCount').val());

        if (isNaN(start) || !Number.isInteger(start) || start < FREQ_MIN || start > FREQ_MAX) {
            layer.msg(I18N.t('start_frequency_must_be','起始频率须为 ') + FREQ_MIN + '~' + FREQ_MAX + I18N.t('integer_mhz',' 的整数 MHz'), {icon: 5});
            return;
        }
        if (isNaN(step) || !Number.isInteger(step) || step < 1) {
            layer.msg(I18N.t('step_must_be_an_integer_mhz_1','步进须为 ≥1 的整数 MHz'), {icon: 5});
            return;
        }
        if (isNaN(count) || !Number.isInteger(count) || count < 1) {
            layer.msg(I18N.t('frequency_dot_count_must_be_an_integer_1','频点数量须为 ≥1 的整数'), {icon: 5});
            return;
        }
        if (start + (count - 1) * step > FREQ_MAX) {
            layer.msg(I18N.t('start_count_1_x_step_must_not_exceed','起始+(频点数-1)×步进 不能超过 ') + FREQ_MAX + ' MHz', {icon: 5});
            return;
        }
        // 先剔除频率为空的占位/未填行（含新建频表预填的空行），避免保存时空行报错
        $('#freqPointRows .freq-point-row').each(function () {
            var f = $(this).find('.fp-freq').val();
            if (f === '' || f === undefined) {
                $(this).remove();
            }
        });
        var existing = $('#freqPointRows .freq-point-row').length;
        if (existing + count > MAX_POINTS) {
            layer.msg(I18N.t('frequency_dot_limit_exceeded_existing','频点超限：现有 ') + existing + I18N.t('added',' + 本次 ') + count + ' > ' + MAX_POINTS, {icon: 5});
            return;
        }
        for (var i = 0; i < count; i++) {
            addFreqPointRow(undefined, start + i * step); // 自动顺序编号
        }
        updateFreqPointCount();
    }

    function removeFreqPointRow(btn) {
        $(btn).closest('.freq-point-row').remove();
        renumberPoints();
        updateFreqPointCount();
    }

    // 删除行后重排频点编号，保持 1..N 连续（自动编号语义）
    function renumberPoints() {
        $('#freqPointRows .freq-point-row').each(function (idx) {
            $(this).find('.fp-point-id').val(idx + 1);
        });
    }

    function updateFreqPointCount() {
        $('#ftPointCount').text($('#freqPointRows .freq-point-row').length);
    }

    function backToFreqTableList() {
        $('#freqTableEditArea').hide();
        $('#freqTableListArea').show();
    }

    // 收集并校验弹窗内表单，返回 {tableId, points} 或 null（null 时已弹提示）
    function collectFreqTable() {
        var tableId = parseInt($('#ftTableId').val(), 10);
        if (isNaN(tableId)) {
            layer.msg(I18N.t('please_enter_the_frequency_table_no_0_99','请输入频表编号（0~99）'), {icon: 5});
            return null;
        }
        if (tableId < 0 || tableId > 99) {
            layer.msg(I18N.t('frequency_table_no_must_be_between_0_and_9','频表编号范围应为 0 到 99'), {icon: 5});
            return null;
        }
        var points = [];
        var seen = {};
        var ok = true;
        $('#freqPointRows .freq-point-row').each(function () {
            var $row = $(this);
            var pid = parseInt($row.find('.fp-point-id').val(), 10);
            var freq = parseInt($row.find('.fp-freq').val(), 10);
            if (isNaN(pid) || pid < 0 || pid > 511) {
                layer.msg(I18N.t('frequency_dot_no_must_be_an_integer_from_0','频点编号须为 0~511 的整数'), {icon: 5});
                ok = false;
                return false;
            }
            if (isNaN(freq) || freq < 470 || freq > 798) {
                layer.msg(I18N.t('frequency_dot_frequency_must_be_an_integer','频点频率须为 470~798 MHz 的整数'), {icon: 5});
                ok = false;
                return false;
            }
            if (seen[pid]) {
                layer.msg(I18N.t('frequency_dot_no','频点编号 ') + pid + I18N.t('is_duplicated',' 重复'), {icon: 5});
                ok = false;
                return false;
            }
            seen[pid] = true;
            points.push({pointId: pid, frequency: freq});
        });
        if (!ok) {
            return null;
        }
        // 频点须按频点号严格递增：频点号越大，对应的频率必须严格越大
        var sortedByPid = points.slice().sort(function (a, b) {
            return a.pointId - b.pointId;
        });
        for (var k = 1; k < sortedByPid.length; k++) {
            if (sortedByPid[k].frequency <= sortedByPid[k - 1].frequency) {
                layer.msg(I18N.t('frequency_dots_must_be_in_ascending_no_ord','频点须按频点号递增：频点号 ') + sortedByPid[k].pointId
                        + I18N.t('frequency_must_be_greater_than_that_of_dot',' 的频率须大于频点号 ') + sortedByPid[k - 1].pointId + I18N.t('frequency',' 的频率'), {icon: 5});
                return null;
            }
        }
        if (!points.length) {
            layer.msg(I18N.t('a_frequency_table_must_contain_at_least_1','频表至少包含 1 个频点'), {icon: 5});
            return null;
        }
        if (points.length > MAX_POINTS) {
            layer.msg(I18N.t('a_frequency_table_contains_at_most','单个频表最多 ') + MAX_POINTS + I18N.t('frequency_dots',' 个频点'), {icon: 5});
            return null;
        }
        return {tableId: tableId, points: points};
    }

    function saveFreqTable() {
        var data = collectFreqTable();
        if (!data) {
            return;
        }
        $.ajax({
            type: 'POST',
            url: apiBase() + '/save',
            data: {tableId: data.tableId, pointsJson: JSON.stringify(data.points)},
            success: function (resp) {
                if (resp && resp.success) {
                    layer.msg(resp.message, {icon: 6, time: 1200});
                    backToFreqTableList();
                    loadFreqTables();          // 刷新弹窗列表（S2）
                    populateFreqTableSelect(); // 刷新面板下拉 + S3/S4（S2）
                } else {
                    layer.msg(resp && resp.message ? resp.message : I18N.t('save_failed','保存失败'), {icon: 5, time: 2000});
                }
            },
            error: function () {
                layer.msg(I18N.t('request_failed_please_try_again','请求失败，请重试'), {icon: 5});
            }
        });
    }

    function deleteFreqTable(id) {
        layer.confirm(I18N.t('delete_frequency_table','确认删除频表 ') + id + I18N.t('including_all_frequency_dots','（含全部频点）？'), {btn: [I18N.t('confirm','确认'), I18N.t('cancel','取消')], icon: 3}, function () {
            $.ajax({
                type: 'POST',
                url: apiBase() + '/delete',
                data: {tableId: id},
                success: function (resp) {
                    layer.closeAll('dialog');
                    if (resp && resp.success) {
                        layer.msg(resp.message, {icon: 6, time: 1200});
                        loadFreqTables();
                        populateFreqTableSelect();
                    } else {
                        layer.msg(resp && resp.message ? resp.message : I18N.t('delete_failed','删除失败'), {icon: 5, time: 2000});
                    }
                },
                error: function () {
                    layer.msg(I18N.t('request_failed_please_try_again','请求失败，请重试'), {icon: 5});
                }
            });
        });
    }

    /* ------------------------- 暴露到全局（供 HTML 内联 onclick 调用） ------------------------- */
    window.openFreqTableEditor = openFreqTableEditor;
    window.openFreqTableEdit = openFreqTableEdit;
    window.addFreqPointRow = addFreqPointRow;
    window.batchAddFreqPoints = batchAddFreqPoints;
    window.removeFreqPointRow = removeFreqPointRow;
    window.saveFreqTable = saveFreqTable;
    window.deleteFreqTable = deleteFreqTable;
    window.backToFreqTableList = backToFreqTableList;
    window.populateFreqTableSelect = populateFreqTableSelect;

    // 页面加载即填充面板下拉框（S2/S3/S4 初始状态）
    $(function () {
        populateFreqTableSelect();
        $('#notAdaHopTable').on('change', updatePointCountLabel);
    });
})(window, jQuery);
