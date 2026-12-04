(function () {
  "use strict";

  var els = {
    ppDirect: document.getElementById("calcPPDirect"),
    sourceGrades: document.getElementById("calcSourceGrades"),
    sourceDirect: document.getElementById("calcSourceDirect"),
    stagesContainer: document.getElementById("calcStages"),
    directCard: document.getElementById("calcDirectCard"),

    attendance: document.getElementById("calcAttendance"),
    attendanceStep: document.getElementById("calcAttendanceStep"),

    pp: document.getElementById("calcPP"),
    meter: document.getElementById("calcMeter"),
    meterFill: document.getElementById("calcMeterFill"),
    stage1Label: document.getElementById("calcStage1Label"),
    stage1Value: document.getElementById("calcStage1Value"),
    stage2Item: document.getElementById("calcStage2Item"),
    stage2Value: document.getElementById("calcStage2Value"),
    attendanceValue: document.getElementById("calcAttendanceValue"),

    status: document.getElementById("calcStatus"),
    statusTitle: document.getElementById("calcStatusTitle"),
    statusText: document.getElementById("calcStatusText"),
    recBox: document.getElementById("calcRecBox"),

    finalCard: document.getElementById("calcFinalCard"),
    finalStep: document.getElementById("calcFinalStep"),
    finalTable: document.getElementById("calcFinalTable")
  };

  var sourceMode = "grades";
  var activitySeq = 0;

  var INPUT_CLASS =
    "w-full px-2.5 py-2 text-sm rounded-sm border border-gray-300 bg-white text-gray-900 focus:outline-none focus:border-primary-500 dark:border-zinc-700 dark:bg-zinc-900 dark:text-zinc-100";

  var stages = [createStage("1"), createStage("2")];

  var GRADE_SCALE = [
    { note: 2, min: 60, label: "Aprobado" },
    { note: 3, min: 71, label: "Bueno" },
    { note: 4, min: 81, label: "Distinguido" },
    { note: 5, min: 91, label: "Sobresaliente" }
  ];

  function createStage(id) {
    return {
      id: id,
      mode: "average",
      partial: document.getElementById("calcP" + id),
      avg: document.getElementById("calcAvg" + id),
      avgPanel: document.getElementById("calcAvgPanel" + id),
      detailPanel: document.getElementById("calcDetailPanel" + id),
      modeDetail: document.getElementById("calcModeDetail" + id),
      rows: document.getElementById("calcActRows" + id),
      add: document.getElementById("calcAddAct" + id),
      summary: document.getElementById("calcWeightSummary" + id),
      activities: []
    };
  }

  function roundHalfUp(value) {
    return Math.floor(value + 0.5);
  }

  function clamp(value, min, max) {
    return Math.min(max, Math.max(min, value));
  }

  function readNumber(input) {
    if (!input) return null;
    var raw = input.value.trim().replace(",", ".");
    if (raw === "") return null;
    var value = Number(raw);
    if (!isFinite(value)) return null;
    return clamp(value, 0, 100);
  }

  function normalizeInput(input) {
    if (!input || input.value.trim() === "") return;
    var value = readNumber(input);
    if (value === null) {
      input.value = "";
      return;
    }
    input.value = String(value);
  }

  function readPoints(input) {
    if (!input) return null;
    var raw = input.value.trim().replace(",", ".");
    if (raw === "") return null;
    var value = Number(raw);
    if (!isFinite(value)) return null;
    return Math.max(0, value);
  }

  function normalizePoints(input) {
    if (!input || input.value.trim() === "") return;
    var value = readPoints(input);
    if (value === null) {
      input.value = "";
      return;
    }
    input.value = String(value);
  }

  function enforcePercentRange(input) {
    if (!input || input.value.trim() === "") return;
    var value = Number(input.value.trim().replace(",", "."));
    if (!isFinite(value)) return;
    if (value > 100) input.value = "100";
    else if (value < 0) input.value = "0";
  }

  function formatNumber(value, decimals) {
    var places = typeof decimals === "number" ? decimals : 1;
    var formatted = value.toFixed(places);
    return formatted.replace(/\.0+$/, "").replace(/(\.\d*?)0+$/, "$1");
  }

  function formatPct(value) {
    return formatNumber(value) + "%";
  }

  /* ---------------------------------------------------------------------
   * Actividades por etapa
   * ------------------------------------------------------------------ */

  function makeField(labelText, input, className) {
    var field = document.createElement("div");
    field.className =
      "flex flex-col gap-1 min-w-0" + (className ? " " + className : "");

    var label = document.createElement("label");
    label.className =
      "text-xs font-semibold text-gray-500 dark:text-zinc-400";
    label.textContent = labelText;

    field.appendChild(label);
    field.appendChild(input);
    return field;
  }

  function createActivityRow(stage, activity) {
    var row = document.createElement("div");
    row.className =
      "flex flex-wrap items-end gap-2 p-3 border border-gray-200 dark:border-zinc-800 rounded-sm bg-gray-50 dark:bg-zinc-950";
    row.dataset.id = activity.id;

    var nameInput = document.createElement("input");
    nameInput.type = "text";
    nameInput.className = INPUT_CLASS;
    nameInput.placeholder = "Ej: Actividad 1";
    nameInput.value = activity.name || "";
    nameInput.setAttribute("aria-label", "Nombre de la actividad");
    nameInput.addEventListener("input", function () {
      activity.name = nameInput.value;
    });

    var maxInput = document.createElement("input");
    maxInput.type = "number";
    maxInput.className = INPUT_CLASS;
    maxInput.min = "0";
    maxInput.step = "0.01";
    maxInput.inputMode = "decimal";
    maxInput.placeholder = "35pts";
    maxInput.setAttribute("aria-label", "Puntaje máximo de la actividad");
    maxInput.value = activity.max || "";
    maxInput.addEventListener("input", function () {
      calculate();
    });
    maxInput.addEventListener("blur", function () {
      normalizePoints(maxInput);
      calculate();
    });

    var obtainedInput = document.createElement("input");
    obtainedInput.type = "number";
    obtainedInput.className = INPUT_CLASS;
    obtainedInput.min = "0";
    obtainedInput.step = "0.01";
    obtainedInput.inputMode = "decimal";
    obtainedInput.placeholder = "24pts";
    obtainedInput.setAttribute("aria-label", "Puntaje obtenido en la actividad");
    obtainedInput.value = activity.obtained || "";
    obtainedInput.addEventListener("input", function () {
      calculate();
    });
    obtainedInput.addEventListener("blur", function () {
      normalizePoints(obtainedInput);
      calculate();
    });

    var weightInput = document.createElement("input");
    weightInput.type = "number";
    weightInput.className = INPUT_CLASS;
    weightInput.min = "0";
    weightInput.max = "100";
    weightInput.step = "0.01";
    weightInput.inputMode = "decimal";
    weightInput.placeholder = "Auto";
    weightInput.setAttribute("aria-label", "Peso de la actividad");
    weightInput.value = activity.weight || "";
    weightInput.addEventListener("input", function () {
      enforcePercentRange(weightInput);
      calculate();
    });
    weightInput.addEventListener("blur", function () {
      normalizeInput(weightInput);
      calculate();
    });

    activity.maxInput = maxInput;
    activity.obtainedInput = obtainedInput;
    activity.weightInput = weightInput;

    var removeButton = document.createElement("button");
    removeButton.type = "button";
    removeButton.className =
      "inline-flex items-center justify-center w-8 h-8 rounded-sm text-gray-400 hover:text-red-600 hover:bg-red-50 dark:hover:bg-red-950/40 cursor-pointer transition-colors";
    removeButton.setAttribute("aria-label", "Eliminar actividad");
    removeButton.innerHTML =
      '<svg width="15" height="15" fill="none" stroke="currentColor" stroke-width="2" viewBox="0 0 24 24" aria-hidden="true"><path stroke-linecap="round" stroke-linejoin="round" d="M6 6l12 12M18 6L6 18"/></svg>';
    removeButton.addEventListener("click", function () {
      stage.activities = stage.activities.filter(function (item) {
        return item.id !== activity.id;
      });
      row.remove();
      calculate();
    });

    row.appendChild(makeField("Actividad", nameInput, "flex-1"));
    row.appendChild(makeField("Total", maxInput, "w-24"));
    row.appendChild(makeField("Alcanzado", obtainedInput, "w-24"));
    row.appendChild(makeField("Peso", weightInput, "w-24"));
    row.appendChild(removeButton);

    return row;
  }

  function addActivity(stage) {
    var activity = {
      id: "act-" + stage.id + "-" + ++activitySeq,
      name: "",
      max: "",
      obtained: "",
      weight: ""
    };

    stage.activities.push(activity);
    stage.rows.appendChild(createActivityRow(stage, activity));
    calculate();
    return activity;
  }

  function computeStageActivities(stage) {
    if (stage.mode === "average") {
      return {
        value: readNumber(stage.avg),
        error: null,
        detail: null,
        manual: true
      };
    }

    var rows = stage.activities
      .map(function (activity) {
        var max = readPoints(activity.maxInput);
        var obtained = readPoints(activity.obtainedInput);
        var grade =
          max !== null && max > 0 && obtained !== null
            ? Math.min(100, (obtained / max) * 100)
            : null;

        return {
          grade: grade,
          weight: readNumber(activity.weightInput)
        };
      })
      .filter(function (row) {
        return row.grade !== null;
      });

    if (rows.length === 0) {
      return {
        value: null,
        error: null,
        detail: { empty: true },
        manual: false
      };
    }

    var specified = 0;
    var blankCount = 0;

    rows.forEach(function (row) {
      if (row.weight === null) blankCount += 1;
      else specified += row.weight;
    });

    if (specified > 100) {
      return {
        value: null,
        error:
          "Los pesos asignados suman " +
          formatPct(specified) +
          ". No pueden superar el 100%.",
        detail: { specified: specified, blankCount: blankCount },
        manual: false
      };
    }

    if (blankCount === 0 && Math.abs(specified - 100) > 0.01) {
      return {
        value: null,
        error:
          "Los pesos deben sumar 100%. Actualmente suman " +
          formatPct(specified) +
          ".",
        detail: { specified: specified, blankCount: blankCount },
        manual: false
      };
    }

    var remaining = Math.max(0, 100 - specified);
    var autoWeight = blankCount > 0 ? remaining / blankCount : 0;
    var weightedSum = 0;
    var totalWeight = 0;

    rows.forEach(function (row) {
      var weight = row.weight === null ? autoWeight : row.weight;
      weightedSum += row.grade * weight;
      totalWeight += weight;
    });

    if (totalWeight <= 0) {
      return {
        value: null,
        error: "Asigná al menos un peso mayor a 0 para calcular.",
        detail: null,
        manual: false
      };
    }

    return {
      value: weightedSum / totalWeight,
      error: null,
      detail: {
        specified: specified,
        blankCount: blankCount,
        autoWeight: autoWeight,
        totalWeight: totalWeight
      },
      manual: false
    };
  }

  function renderStageSummary(stage, result) {
    if (result.error) {
      stage.summary.hidden = false;
      stage.summary.classList.add("calc-summary--error");
      stage.summary.textContent = result.error;
      return;
    }

    stage.summary.hidden = true;
    stage.summary.classList.remove("calc-summary--error");
    stage.summary.textContent = "";
  }

  /* ---------------------------------------------------------------------
   * Cálculo principal
   * ------------------------------------------------------------------ */

  function calculate() {
    var attendance = readNumber(els.attendance);
    var finals =
      attendance === null ? null : attendance < 50 ? 0 : attendance < 70 ? 1 : 2;

    var stageData = stages.map(function (stage) {
      var partial = readNumber(stage.partial);
      var activities = computeStageActivities(stage);
      var activitiesValue = activities.value;
      var value =
        partial !== null && activitiesValue !== null
          ? roundHalfUp(0.5 * partial + 0.5 * activitiesValue)
          : null;

      return {
        partial: partial,
        activities: activities,
        activitiesValue: activitiesValue,
        value: value
      };
    });

    var hasProcess = false;
    var pp = null;

    if (sourceMode === "direct") {
      var directPP = readNumber(els.ppDirect);
      hasProcess = directPP !== null;
      if (hasProcess) pp = roundHalfUp(directPP);
    } else {
      hasProcess =
        stageData[0].value !== null && stageData[1].value !== null;
      if (hasProcess) {
        pp = roundHalfUp((stageData[0].value + stageData[1].value) / 2);
      }
    }

    var minRec = null;
    var recBlock = null;
    var lowIndex = -1;

    if (
      sourceMode === "grades" &&
      hasProcess &&
      pp !== null &&
      pp < 60 &&
      attendance !== null &&
      attendance >= 50
    ) {
      lowIndex =
        stageData[0].value <= stageData[1].value ? 0 : 1;

      var lowActivities = stageData[lowIndex].activitiesValue;
      if (lowActivities !== null && lowActivities >= 60) {
        var otherValue = stageData[1 - lowIndex].value;
        for (var candidate = 0; candidate <= 100; candidate += 1) {
          var candidateStage = roundHalfUp(
            0.5 * candidate + 0.5 * lowActivities
          );
          var candidatePP = roundHalfUp(
            (candidateStage + otherValue) / 2
          );
          if (candidatePP >= 60) {
            minRec = candidate;
            break;
          }
        }
      } else {
        recBlock = "activities";
      }
    }

    if (sourceMode === "grades") {
      stages.forEach(function (stage, index) {
        renderStageSummary(stage, stageData[index].activities);
      });
    }

    updateBreakdown(stageData, attendance, pp);
    updatePP(pp);
    updateStatus({
      stageData: stageData,
      hasProcess: hasProcess,
      pp: pp,
      attendance: attendance,
      finals: finals,
      minRec: minRec,
      recBlock: recBlock,
      lowIndex: lowIndex
    });
    updateFinalCard(pp, attendance);
  }

  function updateBreakdown(stageData, attendance, pp) {
    var direct = sourceMode === "direct";

    els.stage1Label.textContent = direct ? "Proceso" : "Etapa 1";
    els.stage1Value.textContent = direct
      ? pp === null
        ? "--"
        : formatPct(pp)
      : stageData[0].value === null
        ? "--"
        : formatPct(stageData[0].value);

    els.stage2Item.hidden = direct;
    els.stage2Value.textContent =
      stageData[1].value === null ? "--" : formatPct(stageData[1].value);

    els.attendanceValue.textContent =
      attendance === null ? "--" : formatPct(attendance);
  }

  function updatePP(pp) {
    els.pp.innerHTML =
      (pp === null ? "--" : String(pp)) + "<small>%</small>";
    els.meterFill.style.width =
      (pp === null ? 0 : clamp(pp, 0, 100)) + "%";
  }

  function setStatus(tone, title, text, recHtml) {
    els.meter.dataset.tone = tone;
    els.status.dataset.tone = tone;
    els.statusTitle.textContent = title;
    els.statusText.textContent = text;
    els.statusText.hidden = text === "";

    if (recHtml) {
      els.recBox.hidden = false;
      els.recBox.innerHTML = recHtml;
    } else {
      els.recBox.hidden = true;
      els.recBox.innerHTML = "";
    }
  }

  function updateStatus(state) {
    var stageErrors = state.stageData
      .map(function (stage) {
        return stage.activities.error;
      })
      .filter(Boolean);

    if (stageErrors.length > 0) {
      setStatus(
        "danger",
        "Revisá los pesos",
        "Los pesos de las actividades no son válidos",
        stageErrors[0]
      );
      return;
    }

    if (!state.hasProcess || state.attendance === null) {
      setStatus("neutral", "Faltan datos", "");
      return;
    }

    if (state.attendance < 50) {
      setStatus(
        "danger",
        "Sin derecho",
        "Asistencia insuficiente",
        "Con menos de 50% no podés rendir el final ni el recuperatorio."
      );
      return;
    }

    if (state.pp >= 60) {
      var bothFinals = state.finals === 2;
      setStatus(
        "success",
        bothFinals ? "Finales" : "Final",
        bothFinals ? "Ambos exámenes finales" : "Segundo examen final",
        ""
      );
      return;
    }

    if (sourceMode === "direct") {
      setStatus(
        "warning",
        "Recuperatorio",
        "Recuperatorio",
        "Para calcular la nota mínima, cambiá a “Calcular desde notas”."
      );
      return;
    }

    if (state.recBlock === "activities") {
      setStatus(
        "danger",
        "No habilitado",
        "Actividades insuficientes",
        "La etapa con menor promedio necesita al menos 60% en actividades para rendir el recuperatorio."
      );
      return;
    }

    if (state.minRec === null) {
      setStatus(
        "danger",
        "No alcanza",
        "Recuperatorio insuficiente",
        "Ni con 100% en el recuperatorio llegás al 60% de proceso."
      );
      return;
    }

    setStatus(
      "warning",
      "Recuperatorio",
      "",
      "Mínimo requerido: <strong>" + formatPct(state.minRec) + "</strong>"
    );
  }

  /* ---------------------------------------------------------------------
   * Examen final
   * ------------------------------------------------------------------ */

  function findMinEF(pp, minPF) {
    for (var ef = 50; ef <= 100; ef += 1) {
      var pf = roundHalfUp(0.6 * pp + 0.4 * ef);
      if (pf >= minPF) return ef;
    }
    return null;
  }

  function updateFinalCard(pp, attendance) {
    var canTakeFinal =
      pp !== null && pp >= 60 && attendance !== null && attendance >= 50;

    if (!canTakeFinal) {
      els.finalCard.hidden = true;
      return;
    }

    els.finalCard.hidden = false;

    var html = "";

    GRADE_SCALE.forEach(function (item) {
      var required = findMinEF(pp, item.min);

      if (required === null) {
        html +=
          "<tr><td><strong>" +
          item.note +
          "</strong> · " +
          item.label +
          '</td><td class="calc-unreachable">No alcanza</td></tr>';
      } else {
        html +=
          "<tr" +
          (item.note === 2 ? ' data-pass="true"' : "") +
          "><td><strong>" +
          item.note +
          "</strong> · " +
          item.label +
          '</td><td class="calc-ef">' +
          required +
          "%</td></tr>";
      }
    });

    els.finalTable.innerHTML = html;
  }

  /* ---------------------------------------------------------------------
   * Interfaz
   * ------------------------------------------------------------------ */

  function setStageMode(stage, nextMode) {
    stage.mode = nextMode;
    var average = nextMode === "average";

    stage.modeDetail.checked = !average;
    stage.avgPanel.hidden = !average;
    stage.detailPanel.hidden = average;

    calculate();
  }

  stages.forEach(function (stage) {
    stage.modeDetail.addEventListener("change", function () {
      setStageMode(stage, stage.modeDetail.checked ? "detail" : "average");
    });

    stage.add.addEventListener("click", function () {
      var activity = addActivity(stage);
      activity.maxInput.focus();
    });

    [stage.partial, stage.avg].forEach(function (input) {
      input.addEventListener("input", function () {
        enforcePercentRange(input);
        calculate();
      });
      input.addEventListener("blur", function () {
        normalizeInput(input);
        calculate();
      });
    });
  });

  [els.ppDirect, els.attendance].forEach(function (input) {
    input.addEventListener("input", function () {
      enforcePercentRange(input);
      calculate();
    });
    input.addEventListener("blur", function () {
      normalizeInput(input);
      calculate();
    });
  });

  function setSourceMode(nextMode) {
    sourceMode = nextMode;
    var grades = sourceMode === "grades";

    els.sourceGrades.setAttribute("aria-pressed", String(grades));
    els.sourceDirect.setAttribute("aria-pressed", String(!grades));
    els.stagesContainer.hidden = !grades;
    els.directCard.hidden = grades;
    els.attendanceStep.textContent = grades ? "3" : "2";
    els.finalStep.textContent = grades ? "4" : "3";

    calculate();
  }

  els.sourceGrades.addEventListener("click", function () {
    setSourceMode("grades");
  });

  els.sourceDirect.addEventListener("click", function () {
    setSourceMode("direct");
  });

  setSourceMode("grades");
})();
