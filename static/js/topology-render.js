/*
 * topology-render.js —— 拓扑图共享渲染模块（手写零依赖）
 *
 * 原 wangluotuopu.html 与 userDevMessage.html 各自复制了一份拓扑绘制逻辑且已分叉。
 * 本文件将其收敛为单一实现：力导向布局（尊重链路结构，不再固定星型）、连线方向箭头、
 * 节点选中高亮、hover 提示、滚轮缩放 / 拖拽平移、签名去重轮询、全局 querySnr。
 *
 * 两页通过 init(config) 的参数化差异共存：
 *   svgId        画布 <svg> 的 id
 *   snrUrl       信噪比查询接口（wangluotuopu -> tuopu/snr；userDevMessage -> devMessage/snr）
 *   snapshotUrl  拓扑快照接口（可选；提供则自动轮询）
 *   pollInterval 轮询间隔（毫秒），默认 3000
 *   onNodeClick(nodeId, rows)  节点被点击时的页面级回调（如打开邻接表）
 *   renderAdjacency(rows)      用邻接数据刷新页面邻接容器
 *   applyOverview(data)        用快照刷新页面概览字段（在线数/当前节点/链路数/质量灯/提示）
 *   qualityOf(link)            返回 'good'|'warn'|'bad'|null，用于连线着色（可选，后续接 SNR 时启用）
 *   qualityLabel(link)         返回连线质量文案（可选）
 */
(function (global) {
    'use strict';

    var SVG_NS = "http://www.w3.org/2000/svg";

    function createSvgElement(tagName, attributes) {
        var element = document.createElementNS(SVG_NS, tagName);
        for (var key in attributes) {
            if (Object.prototype.hasOwnProperty.call(attributes, key)) {
                element.setAttribute(key, attributes[key]);
            }
        }
        return element;
    }

    /* ---- 信噪比相关辅助 ----
     * 阈值不再在前端维护：后端 TopologyLinkView 已按 data/threshold.json 的 snr 段定档，
     * 结果随快照下发在 link.snrQuality 上（good / warn / bad / unknown）。
     * 前端只读不算，改阈值改配置文件即可，无需动这里的代码。
     */

    var SNR_FAILED = -128;

    /* 有效数值判定：null / undefined 表示未查询过，-128 是查询失败哨兵，两者都不是真实测量值。 */
    function snrHasValue(value) {
        return typeof value === "number" && value > SNR_FAILED;
    }

    /* 链路质量定档：直接取后端算好的结果，未知档位返回 null，交由调用方用默认色。 */
    function snrQualityOf(link) {
        var quality = link.snrQuality;
        return (quality === "good" || quality === "warn" || quality === "bad") ? quality : null;
    }

    function snrQualityLabel(link) {
        if (link.snrForwardLabel === undefined && link.snrReverseLabel === undefined) { return ""; }
        return I18N.t('node','节点') + link.fromNodeId + I18N.t('to_node','→节点') + link.toNodeId + "：" + (link.snrForwardLabel || "--")
            + I18N.t('node_2',' ｜ 节点') + link.toNodeId + I18N.t('to_node','→节点') + link.fromNodeId + "：" + (link.snrReverseLabel || "--");
    }

    /* 连线中点标签，形如 "24 ↔ 26"；两端都无数据时返回 null（不绘制标签）。 */
    function snrLinkLabel(link) {
        var f = snrHasValue(link.snrForward) ? link.snrForward : null;
        var r = snrHasValue(link.snrReverse) ? link.snrReverse : null;
        if (f === null && r === null) { return null; }
        return (f === null ? "--" : f) + " ↔ " + (r === null ? "--" : r);
    }

    /* 拓扑结构签名：只比节点 ID 与边的两端 ID，不含信噪比数值。
     * 若把数值也算进签名，每查一次信噪比都会触发力导向布局重算，节点位置会跳动。 */
    function topologySignature(nodes, links) {
        var nodeIds = [];
        var edges = [];
        var i;
        for (i = 0; i < nodes.length; i++) { nodeIds.push(nodes[i].nodeId); }
        for (i = 0; i < links.length; i++) { edges.push(links[i].fromNodeId + "-" + links[i].toNodeId); }
        return nodeIds.join(",") + "|" + edges.join(",");
    }

    /* 信噪比数据签名：只比各链路的两个数值与质量档位，用于判断「是否需要重绘」。
     * 与 topologySignature 分开：前者变化只需重绘，后者变化才需要重算布局。
     * 带上 snrQuality 是为了支持阈值热重载——只改 data/threshold.json 时数值没变，
     * 但档位会变，签名随之变化才能触发重绘把新颜色画出来。 */
    function snrSignature(links) {
        var parts = [];
        for (var i = 0; i < links.length; i++) {
            parts.push(links[i].snrForward + "/" + links[i].snrReverse + "/" + (links[i].snrQuality || ""));
        }
        return parts.join(",");
    }

    function textCell(text, className) {
        var td = document.createElement("td");
        td.textContent = (text !== null && text !== undefined) ? text : "";
        if (className) { td.className = className; }
        return td;
    }

    /* 信噪比单元格：未查询过（null）与查询失败（<= -128）都显示 --，后者附加「查询失败」提示。 */
    function snrCell(value, label) {
        var td = document.createElement("td");
        var failed = (typeof value === "number" && value <= SNR_FAILED);
        if (label !== null && label !== undefined && label !== "") {
            td.textContent = label;
        } else {
            td.textContent = failed ? "--" : (value + " dB");
        }
        if (failed) {
            td.setAttribute("title", I18N.t('query_failed','查询失败'));
            td.className = "snr-failed";
        }
        return td;
    }

    function TopologyRenderer() {
        this._config = null;
        this._svg = null;
        this._nodes = [];
        this._links = [];
        this._positions = {};
        this._lastSig = "";
        this._lastDataSig = "";
        this._selectedNodeId = null;
        this._view = { x: 0, y: 0, w: 760, h: 440 };
        this._tooltip = null;
        this._pollTimer = null;
        this._dragging = false;
        this._dragMoved = false;
        this._dragStart = null;
    }

    TopologyRenderer.prototype.init = function (config) {
        this._config = config || {};
        if (!this._config.pollInterval) { this._config.pollInterval = 3000; }
        // 页面未自定义时启用内置的信噪比着色与文案钩子，两页共用同一套口径
        if (!this._config.qualityOf) { this._config.qualityOf = snrQualityOf; }
        if (!this._config.qualityLabel) { this._config.qualityLabel = snrQualityLabel; }
        this._svg = document.getElementById(this._config.svgId || "topologySvg");
        this._ensureTooltip();
        this._bindInteractions();
        global.__topoInstance = this;
        return this;
    };

    TopologyRenderer.prototype._ensureTooltip = function () {
        if (this._tooltip) { return; }
        var tip = document.createElement("div");
        tip.style.cssText = "position:absolute;z-index:9999;pointer-events:none;display:none;" +
            "max-width:240px;padding:6px 10px;border-radius:6px;background:rgba(7,23,48,0.95);" +
            "border:1px solid rgba(117,176,255,0.4);color:#dbe9ff;font-size:12px;line-height:1.5;";
        document.body.appendChild(tip);
        this._tooltip = tip;
    };

    TopologyRenderer.prototype._showTip = function (text, evt) {
        if (!this._tooltip) { return; }
        this._tooltip.textContent = text;
        this._tooltip.style.display = "block";
        this._moveTip(evt);
    };

    TopologyRenderer.prototype._moveTip = function (evt) {
        if (!this._tooltip) { return; }
        var x = (evt.clientX || 0) + 12;
        var y = (evt.clientY || 0) + 12;
        this._tooltip.style.left = x + "px";
        this._tooltip.style.top = y + "px";
    };

    TopologyRenderer.prototype._hideTip = function () {
        if (this._tooltip) { this._tooltip.style.display = "none"; }
    };

    TopologyRenderer.prototype.setData = function (nodes, links) {
        this.updateData(nodes, links, true);
    };

    /**
     * 更新拓扑数据。
     *
     * @param recompute 是否重算力导向布局。
     *   数据任何时候都要更新——信噪比是挂在 link 上的，不更新的话 render() 画的永远是旧对象；
     *   但布局只在节点/边的结构变化时才重算，否则每次数值变化都会让节点位置跳动，
     *   且白白跑 320 次迭代的双层循环。
     */
    TopologyRenderer.prototype.updateData = function (nodes, links, recompute) {
        this._nodes = nodes || [];
        this._links = links || [];
        if (recompute) {
            this._positions = this._computeLayout(this._nodes, this._links, 760, 440);
        }
    };

    TopologyRenderer.prototype.getLinks = function () { return this._links; };
    TopologyRenderer.prototype.getNodes = function () { return this._nodes; };

    /* 力导向布局：斥力（全节点对）+ 引力（仅相连节点）+ 边界约束 + 碰撞半径 */
    TopologyRenderer.prototype._computeLayout = function (nodes, links, width, height) {
        var n = nodes.length;
        var positions = {};
        if (n === 0) { return positions; }

        var i, node, angle;
        for (i = 0; i < n; i++) {
            node = nodes[i];
            angle = (Math.PI * 2 * i) / n - Math.PI / 2;
            positions[node.nodeId] = {
                x: width / 2 + Math.cos(angle) * Math.min(width * 0.32, 210),
                y: height / 2 + Math.sin(angle) * Math.min(height * 0.32, 150),
                fixed: false
            };
        }
        if (n === 1) {
            positions[nodes[0].nodeId] = { x: width / 2, y: height / 2, fixed: false };
        }

        var nodeIds = [];
        for (i = 0; i < n; i++) { nodeIds.push(nodes[i].nodeId); }

        var iterations = 320;
        var repulsion = 6000;
        var springLen = Math.sqrt((width * height) / Math.max(n, 1)) * 0.9;
        var springK = 0.05;
        var disp = {};
        var a, b, dx, dy, dist2, dist, rep, fx, fy, ddx, ddy, ddist, attract, ax, ay, p, d, dl, lim, temp;
        var li, l, it, j;

        for (it = 0; it < iterations; it++) {
            for (i = 0; i < nodeIds.length; i++) { disp[nodeIds[i]] = { x: 0, y: 0 }; }

            for (i = 0; i < nodeIds.length; i++) {
                for (j = i + 1; j < nodeIds.length; j++) {
                    a = positions[nodeIds[i]];
                    b = positions[nodeIds[j]];
                    dx = a.x - b.x;
                    dy = a.y - b.y;
                    dist2 = dx * dx + dy * dy;
                    if (dist2 < 0.01) {
                        dist2 = 0.01;
                        dx = (i - j) * 0.5 + 0.1;
                        dy = (j - i) * 0.5 + 0.1;
                    }
                    dist = Math.sqrt(dist2);
                    rep = repulsion / dist2;
                    fx = (dx / dist) * rep;
                    fy = (dy / dist) * rep;
                    disp[nodeIds[i]].x += fx;
                    disp[nodeIds[i]].y += fy;
                    disp[nodeIds[j]].x -= fx;
                    disp[nodeIds[j]].y -= fy;
                }
            }

            for (li = 0; li < links.length; li++) {
                l = links[li];
                a = positions[l.fromNodeId];
                b = positions[l.toNodeId];
                if (!a || !b) { continue; }
                ddx = a.x - b.x;
                ddy = a.y - b.y;
                ddist = Math.sqrt(ddx * ddx + ddy * ddy) || 0.01;
                attract = springK * (ddist - springLen);
                ax = (ddx / ddist) * attract;
                ay = (ddy / ddist) * attract;
                disp[l.fromNodeId].x -= ax;
                disp[l.fromNodeId].y -= ay;
                disp[l.toNodeId].x += ax;
                disp[l.toNodeId].y += ay;
            }

            temp = 1 - it / iterations;
            for (i = 0; i < nodeIds.length; i++) {
                p = positions[nodeIds[i]];
                if (p.fixed) { continue; }
                d = disp[nodeIds[i]];
                dl = Math.sqrt(d.x * d.x + d.y * d.y) || 0.01;
                lim = Math.min(dl, 28) * (0.35 + 0.65 * temp);
                p.x += (d.x / dl) * lim;
                p.y += (d.y / dl) * lim;
                var pad = 34;
                p.x = Math.max(pad, Math.min(width - pad, p.x));
                p.y = Math.max(pad, Math.min(height - pad, p.y));
            }
        }
        return positions;
    };

    TopologyRenderer.prototype._selectNode = function (nodeId) {
        var wasSelected = this._selectedNodeId;
        this._selectedNodeId = (this._selectedNodeId === nodeId) ? null : nodeId;
        if (wasSelected !== null && this._selectedNodeId === null
            && typeof this._config.onSelectionCleared === "function") {
            this._config.onSelectionCleared();
        }
        this.render();
    };

    TopologyRenderer.prototype.render = function () {
        var svg = this._svg;
        if (!svg) { return; }
        while (svg.firstChild) { svg.removeChild(svg.firstChild); }

        var view = this._view;
        svg.setAttribute("viewBox", view.x + " " + view.y + " " + view.w + " " + view.h);

        var width = view.w, height = view.h;
        var positions = this._positions;

        if (!this._nodes || this._nodes.length === 0) {
            svg.appendChild(createSvgElement("text", {
                x: width / 2, y: height === 440 ? 220 : height / 2,
                "text-anchor": "middle", fill: "#7ea4cc", "font-size": "14"
            })).textContent = I18N.t('no_topology_data_available','暂无拓扑数据');
            return;
        }

        var bg = createSvgElement("rect", {
            x: view.x, y: view.y, width: view.w, height: view.h,
            fill: "transparent", stroke: "rgba(115,176,255,0.12)", rx: 10, ry: 10
        });
        bg.addEventListener("mousedown", this._onBgDown.bind(this));
        svg.appendChild(bg);

        var qualityOf = this._config.qualityOf;
        var qualityLabel = this._config.qualityLabel;
        var selectedId = this._selectedNodeId;
        var self = this;

        for (var li = 0; li < this._links.length; li++) {
            var link = this._links[li];
            var from = positions[link.fromNodeId];
            var to = positions[link.toNodeId];
            if (!from || !to) { continue; }
            var dim = selectedId !== null && link.fromNodeId !== selectedId && link.toNodeId !== selectedId;

            var color = "#5dabff";
            var w = 2.4;
            if (qualityOf) {
                var q = qualityOf(link);
                if (q === "good") { color = "#4caf50"; }
                else if (q === "warn") { color = "#ffeb3b"; w = 2.8; }
                else if (q === "bad") { color = "#f44336"; w = 3.0; }
            }

            var line = createSvgElement("line", {
                x1: from.x, y1: from.y, x2: to.x, y2: to.y,
                stroke: dim ? "rgba(93,171,255,0.18)" : color,
                "stroke-width": w
            });
            // 中点双向信噪比标签：仅当至少一个方向有数据时才绘制，避免无数据时满屏 "--"
            var tagFill = dim ? "#9db2ca" : "#0f2a4a";
            var tag = null;
            var label = snrLinkLabel(link);
            if (label) {
                tag = createSvgElement("text", {
                    x: (from.x + to.x) / 2, y: ((from.y + to.y) / 2) - 6,
                    "text-anchor": "middle", fill: tagFill, "font-size": "11",
                    "pointer-events": "none"
                });
                tag.textContent = label;
            }
            (function (s, lk, tagEl, baseFill) {
                line.addEventListener("mouseenter", function (e) {
                    // hover 时把该连线的标签加粗提亮，链路密集时便于看清读的是哪条
                    if (tagEl) {
                        tagEl.setAttribute("font-weight", "700");
                        tagEl.setAttribute("fill", "#072344");
                    }
                    var txt = (lk.relationLabel || (lk.fromNodeId + " ↔ " + lk.toNodeId));
                    if (qualityLabel) { var ql = qualityLabel(lk); if (ql) { txt += "：" + ql; } }
                    s._showTip(txt, e);
                });
                line.addEventListener("mousemove", function (e) { s._moveTip(e); });
                line.addEventListener("mouseleave", function () {
                    if (tagEl) {
                        tagEl.removeAttribute("font-weight");
                        tagEl.setAttribute("fill", baseFill);
                    }
                    s._hideTip();
                });
            })(self, link, tag, tagFill);
            svg.appendChild(line);
            if (tag) { svg.appendChild(tag); }
        }

        for (var ni = 0; ni < this._nodes.length; ni++) {
            var node = this._nodes[ni];
            var pos = positions[node.nodeId];
            if (!pos) { continue; }
            var nodeDim = selectedId !== null && selectedId !== node.nodeId;
            var group = createSvgElement("g", {});
            var radius = node.current ? 25 : 21;
            var fillColor = node.current ? "#1ee3ff" : "#4f8bff";
            var strokeColor = node.current ? "#eff7ff" : "#d2e7ff";

            group.appendChild(createSvgElement("circle", {
                cx: pos.x, cy: pos.y, r: radius,
                fill: fillColor,
                "fill-opacity": nodeDim ? "0.35" : (node.current ? "0.95" : "0.82"),
                stroke: strokeColor,
                "stroke-width": node.current ? "2.5" : "1.6",
                "stroke-opacity": nodeDim ? "0.4" : "1"
            }));

            var idText = createSvgElement("text", {
                x: pos.x, y: pos.y + 5, "text-anchor": "middle",
                fill: "#072344", "font-size": node.current ? "15" : "14", "font-weight": "700",
                "pointer-events": "none"
            });
            idText.textContent = node.nodeId;
            group.appendChild(idText);

            group.setAttribute("style", "cursor:pointer");
            group.setAttribute("title", (node.label || (I18N.t('node','节点') + node.nodeId)) + (node.current ? I18N.t('current_node_2','（当前节点）') : ""));

            (function (s, nd) {
                group.addEventListener("click", function (e) {
                    e.stopPropagation();
                    s._selectNode(nd.nodeId);
                    if (typeof s._config.onNodeClick === "function") {
                        var rows = s._links.filter(function (lk) {
                            return lk.fromNodeId === nd.nodeId || lk.toNodeId === nd.nodeId;
                        });
                        s._config.onNodeClick(nd.nodeId, rows);
                    }
                });
                group.addEventListener("mouseenter", function (e) {
                    s._showTip((nd.label || (I18N.t('node','节点') + nd.nodeId)) + (nd.current ? I18N.t('current_node_2','（当前节点）') : "") + I18N.t('click_to_view_adjacency','：点击查看邻接'), e);
                });
                group.addEventListener("mousemove", function (e) { s._moveTip(e); });
                group.addEventListener("mouseleave", function () { s._hideTip(); });
            })(self, node);

            svg.appendChild(group);
        }
    };

    TopologyRenderer.prototype._bindInteractions = function () {
        var self = this;
        if (!this._svg) { return; }

        this._svg.addEventListener("wheel", function (e) {
            e.preventDefault();
            var view = self._view;
            var scale = e.deltaY > 0 ? 1.1 : 0.9;
            var newW = view.w * scale;
            var newH = view.h * scale;
            if (newW < 200 || newW > 3000) { return; }
            var rect = self._svg.getBoundingClientRect();
            if (!rect.width || !rect.height) { return; }
            var px = view.x + ((e.clientX - rect.left) / rect.width) * view.w;
            var py = view.y + ((e.clientY - rect.top) / rect.height) * view.h;
            view.x = px - (px - view.x) * scale;
            view.y = py - (py - view.y) * scale;
            view.w = newW;
            view.h = newH;
            self.render();
        }, { passive: false });

        this._svg.addEventListener("mouseup", function () {
            if (self._dragging) {
                self._dragging = false;
                if (!self._dragMoved && self._selectedNodeId !== null) {
                    self._selectedNodeId = null;
                    self.render();
                }
                self._dragMoved = false;
            }
        });
        this._svg.addEventListener("mouseleave", function () {
            self._dragging = false;
            self._dragMoved = false;
        });

        document.addEventListener("mousemove", function (e) {
            if (!self._dragging) { return; }
            var dx = e.clientX - self._dragStart.x;
            var dy = e.clientY - self._dragStart.y;
            if (Math.abs(dx) > 3 || Math.abs(dy) > 3) { self._dragMoved = true; }
            var rect = self._svg.getBoundingClientRect();
            if (!rect.width || !rect.height) { return; }
            var sx = self._view.w / rect.width;
            var sy = self._view.h / rect.height;
            self._view.x = self._dragStart.vx - dx * sx;
            self._view.y = self._dragStart.vy - dy * sy;
            self.render();
        });
    };

    TopologyRenderer.prototype._onBgDown = function (e) {
        this._dragging = true;
        this._dragMoved = false;
        this._dragStart = { x: e.clientX, y: e.clientY, vx: this._view.x, vy: this._view.y };
    };

    TopologyRenderer.prototype.applySnapshot = function (data) {
        if (!data) { return; }
        if (typeof this._config.applyOverview === "function") {
            this._config.applyOverview(data);
        }
        var sig = "";
        if (data.topologyNodes && data.topologyLinks) {
            // 签名只比结构（节点与边的 ID），不含信噪比数值：
            // 数值变化只需重绘连线，不必重算力导向布局（否则每查一次信噪比节点都会跳位）。
            // 但数据本身必须每次都更新，否则 _links 里还是旧对象，render() 画不出新数值。
            sig = topologySignature(data.topologyNodes, data.topologyLinks);
            var structureChanged = (sig !== this._lastSig);
            this.updateData(data.topologyNodes, data.topologyLinks, structureChanged);
            if (structureChanged) {
                this._lastSig = sig;
                this._selectedNodeId = null;
            }
        }
        if (typeof this._config.renderAdjacency === "function") {
            this._config.renderAdjacency(data.adjacencyRows || data.topologyLinks || this._links);
        }
        // 结构或数值任一变化才重绘；都没变就跳过，避免每 3 秒重建上百个 SVG 元素。
        // 重绘走已缓存的 _positions，不会重算布局。
        var dataSig = sig + "#" + snrSignature(data.topologyLinks || []);
        if (dataSig !== this._lastDataSig) {
            this._lastDataSig = dataSig;
            this.render();
        }
    };

    TopologyRenderer.prototype.startPolling = function () {
        var self = this;
        var url = this._config.snapshotUrl;
        if (!url || !global.jQuery) { return; }
        function tick() {
            global.jQuery.getJSON(url, function (data) {
                self.applySnapshot(data);
            }).fail(function () {
                // 网络异常静默跳过，下次轮询自动恢复
            });
        }
        tick();
        this._pollTimer = setInterval(tick, this._config.pollInterval || 3000);
    };

    TopologyRenderer.prototype.stopPolling = function () {
        if (this._pollTimer) {
            clearInterval(this._pollTimer);
            this._pollTimer = null;
        }
    };

    /* 清空节点选中态（点击弹窗关闭等场景由页面主动调用），仅在确有选中时重绘 */
    TopologyRenderer.prototype.clearSelection = function () {
        if (this._selectedNodeId !== null) {
            this._selectedNodeId = null;
            this.render();
            if (typeof this._config.onSelectionCleared === "function") {
                this._config.onSelectionCleared();
            }
        }
    };

    /* 取出与指定节点相连的边。
     * 下钻态（点击某节点只看它的邻接边）下，每次轮询都用最新的 links 重新过滤一遍：
     * 行集合保持不变，但行内容（信噪比等）是最新的。
     * 若下钻期间直接跳过渲染，弹窗/卡片里的数值就会一直停在打开那一刻。 */
    TopologyRenderer.filterLinksByNode = function (links, nodeId) {
        var result = [];
        if (!links) { return result; }
        for (var i = 0; i < links.length; i++) {
            if (links[i].fromNodeId === nodeId || links[i].toNodeId === nodeId) {
                result.push(links[i]);
            }
        }
        return result;
    };

    /* 邻接表行渲染（两页共用）。
     * 原先 wangluotuopu.html 的 renderAdjacencyTable 与 userDevMessage.html 的 rebuildAdjacencyModal
     * 各复制一份且已分叉，此处收敛为单一实现，页面只传容器与数据。
     * 列：起点节点 / 终点节点 / 连接状态 / 起点→终点 / 终点→起点 / 操作
     *
     * options: colspan（默认 6）、emptyText、buttonText
     */
    TopologyRenderer.renderAdjacencyRows = function (tbody, rows, options) {
        if (!tbody) { return; }
        var opt = options || {};
        var colspan = opt.colspan || 6;
        var emptyText = opt.emptyText || I18N.t('no_link_relationship_is_currently_identifi','当前未识别到链路关系');
        var buttonText = opt.buttonText || I18N.t('view_signal_to_noise_ratio','查看信噪比');

        tbody.innerHTML = "";
        if (!rows || rows.length === 0) {
            var emptyTr = document.createElement("tr");
            var emptyTd = document.createElement("td");
            emptyTd.setAttribute("colspan", String(colspan));
            emptyTd.className = "empty-state";
            emptyTd.textContent = emptyText;
            emptyTr.appendChild(emptyTd);
            tbody.appendChild(emptyTr);
            return;
        }

        for (var i = 0; i < rows.length; i++) {
            var row = rows[i];
            var tr = document.createElement("tr");

            tr.appendChild(textCell(row.fromLabel));
            tr.appendChild(textCell(row.toLabel));

            var tdStatus = document.createElement("td");
            var pill = document.createElement("span");
            pill.className = "status-pill";
            pill.textContent = I18N.t('connected','已连接');
            tdStatus.appendChild(pill);
            tr.appendChild(tdStatus);

            tr.appendChild(snrCell(row.snrForward, row.snrForwardLabel));
            tr.appendChild(snrCell(row.snrReverse, row.snrReverseLabel));

            var tdAction = document.createElement("td");
            var btn = document.createElement("button");
            btn.type = "button";
            btn.className = "btn btn-primary btn-xs btn-query";
            btn.setAttribute("data-from", row.fromNodeId != null ? row.fromNodeId : "");
            btn.setAttribute("data-to", row.toNodeId != null ? row.toNodeId : "");
            btn.setAttribute("data-label", row.relationLabel != null ? row.relationLabel : "");
            btn.setAttribute("onclick", "querySnr(this)");
            btn.textContent = buttonText;
            tdAction.appendChild(btn);
            tr.appendChild(tdAction);

            tbody.appendChild(tr);
        }
    };

    /* 供内联 onclick="querySnr(this)" 调用：读取按钮 data-* 并 POST 到配置中的 snrUrl */
    TopologyRenderer.querySnr = function (button) {
        var cfg = (global.__topoInstance && global.__topoInstance._config) || {};
        var url = cfg.snrUrl || "tuopu/snr";
        var $ = global.jQuery;
        if (!$ || !button) { return; }
        var fromNodeId = $(button).attr("data-from");
        var toNodeId = $(button).attr("data-to");
        var relationLabel = $(button).attr("data-label");
        $.ajax({
            type: "POST",
            url: url,
            data: { fromNodeId: fromNodeId, toNodeId: toNodeId },
            success: function (response) {
                if (response && response.success) {
                    var status = document.getElementById("lastQueryStatus");
                    if (status) {
                        status.textContent = I18N.t('last_query','最近查询：') + relationLabel + I18N.t('command_sent_result_will_appear_within_3_s','（指令已发送，结果将在 3 秒内显示）');
                    }
                    if (global.layer) { global.layer.msg(response.message, { icon: 6, time: 1500 }); }
                    return;
                }
                if (global.layer) {
                    global.layer.msg(response && response.message ? response.message : I18N.t('query_sending_failed','查询发送失败'), { icon: 5, time: 2000 });
                }
            },
            error: function () {
                if (global.layer) { global.layer.msg(I18N.t('request_failed_please_try_again','请求失败，请重试'), { icon: 5, time: 2000 }); }
            }
        });
    };

    global.TopologyRenderer = TopologyRenderer;
    global.querySnr = TopologyRenderer.querySnr;

})(window);
