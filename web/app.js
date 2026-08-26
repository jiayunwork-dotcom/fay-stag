"use strict";

const $ = (id) => document.getElementById(id);

function payload() {
  return {
    name: "web",
    radius_m: Number($("radius").value),
    rho_inf: Number($("rho").value),
    velocity_ms: Number($("vel").value),
    t_inf_k: Number($("tinf").value),
    t_wall_k: Number($("twall").value),
    lewis: Number($("lewis").value),
  };
}

function showError(msg) {
  $("err-text").textContent = msg;
  $("err-panel").hidden = false;
}

function hideError() {
  $("err-panel").hidden = true;
}

function fillTable(rows) {
  const tb = $("out-table");
  tb.innerHTML = "";
  for (const [k, v] of rows) {
    const tr = document.createElement("tr");
    tr.innerHTML = "<td>" + k + "</td><td>" + v + "</td>";
    tb.appendChild(tr);
  }
}

async function loadExample() {
  hideError();
  $("hint").textContent = "正在读取 /api/example …";
  try {
    const resp = await fetch("/api/example");
    const data = await resp.json();
    if (!resp.ok) throw new Error(data.error || "示例加载失败");
    $("radius").value = data.radius_m;
    $("rho").value = data.rho_inf;
    $("vel").value = data.velocity_ms;
    $("tinf").value = data.t_inf_k;
    $("twall").value = data.t_wall_k;
    $("lewis").value = data.lewis;
    $("hint").textContent = "已加载 LEO 再入算例。点“求热流”看 q_stag。";
  } catch (e) {
    showError(String(e));
  }
}

async function runHeat() {
  hideError();
  try {
    const resp = await fetch("/api/heat", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify(payload()),
    });
    const data = await resp.json();
    if (!resp.ok) throw new Error(data.error || "HTTP " + resp.status);
    $("out-panel").hidden = false;
    fillTable([
      ["驻点热流 q (W/m²)", data.stag_flux_wm2.toPrecision(6)],
      ["冷壁热流 (W/m²)", data.cold_wall_wm2.toPrecision(6)],
      ["滞止焓 h0 (J/kg)", data.enthalpy0_jkg.toPrecision(6)],
      ["壁焓 hw (J/kg)", data.wall_enthalpy_jkg.toPrecision(6)],
      ["焓差驱动比", data.driver_ratio.toPrecision(4)],
    ]);
    $("hint").textContent = "数值全部来自后端 Fay–Riddell 公式。";
  } catch (e) {
    showError(String(e));
  }
}

$("btn-example").addEventListener("click", loadExample);
$("btn-heat").addEventListener("click", runHeat);
