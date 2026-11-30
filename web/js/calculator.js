(function () {
  "use strict";

  var els = {
    p1: document.getElementById("calcP1"),
    p2: document.getElementById("calcP2"),
    ppDirect: document.getElementById("calcPPDirect"),
    sourceGrades: document.getElementById("calcSourceGrades"),
    sourceDirect: document.getElementById("calcSourceDirect"),
    partialCard: document.getElementById("calcPartialCard"),
    directCard: document.getElementById("calcDirectCard"),
    tasksCard: document.getElementById("calcTasksCard"),

    modeAverage: document.getElementById("calcModeAverage"),
    modeDetail: document.getElementById("calcModeDetail"),
    averagePanel: document.getElementById("calcAveragePanel"),
    detailPanel: document.getElementById("calcDetailPanel"),
    taskAverage: document.getElementById("calcTaskAverage"),
    taskRows: document.getElementById("calcTaskRows"),
    addTask: document.getElementById("calcAddTask"),
    weightSummary: document.getElementById("calcWeightSummary"),

    attendance: document.getElementById("calcAttendance"),
    attendanceStep: document.getElementById("calcAttendanceStep"),

    pp: document.getElementById("calcPP"),
    meter: document.getElementById("calcMeter"),
    meterFill: document.getElementById("calcMeterFill"),
    partialLabel: document.getElementById("calcPartialLabel"),
    partialValue: document.getElementById("calcPartialValue"),
    taskBreakdown: document.getElementById("calcTaskBreakdown"),
    taskValue: document.getElementById("calcTaskValue"),
    attendanceValue: document.getElementById("calcAttendanceValue"),

    status: document.getElementById("calcStatus"),
    statusTitle: document.getElementById("calcStatusTitle"),
    statusText: document.getElementById("calcStatusText"),
    recBox: document.getElementById("calcRecBox"),

    finalCard: document.getElementById("calcFinalCard"),
    finalStep: document.getElementById("calcFinalStep"),
    finalSub: document.getElementById("calcFinalSub"),
    finalTable: document.getElementById("calcFinalTable")
  };

  var mode = "average";
  var sourceMode = "grades";
  var taskSeq = 0;
  var tasks = [];

  var GRADE_SCALE = [
    { note: 2, min: 60, label: "Aprobado" },
    { note: 3, min: 71, label: "Bueno" },
    { note: 4, min: 81, label: "Distinguido" },
    { note: 5, min: 91, label: "Sobresaliente" }
  ];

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
   * Tareas y laboratorios
   * ------------------------------------------------------------------ */

  function makeField(labelText, input, className) {
    var field = document.createElement("div");
    field.className = "calc-task-field" + (className ? " " + className : "");

    var label = document.createElement("label");
    label.className = "calc-task-label";
    label.textContent = labelText;

    field.appendChild(label);
    field.appendChild(input);
    return field;
  }

  function createTaskRow(task) {
    var row = document.createElement("div");
    row.className = "calc-task-row";
    row.dataset.id = task.id;

    var nameInput = document.createElement("input");
    nameInput.type = "text";
    nameInput.className = "calc-input";
    nameInput.placeholder = "Ej: Tarea 1";
    nameInput.value = task.name || "";
    nameInput.setAttribute("aria-label", "Nombre de la actividad");
    nameInput.addEventListener("input", function () {
      task.name = nameInput.value;
    });

    var gradeInput = document.createElement("input");
    gradeInput.type = "number";
    gradeInput.className = "calc-input";
    gradeInput.min = "0";
    gradeInput.max = "100";
    gradeInput.step = "0.01";
    gradeInput.inputMode = "decimal";
    gradeInput.placeholder = "%";
    gradeInput.setAttribute("aria-label", "Nota de la actividad");
    gradeInput.value = task.grade || "";
    gradeInput.addEventListener("input", function () {
      enforcePercentRange(gradeInput);
      calculate();
    });
    gradeInput.addEventListener("blur", function () {
      normalizeInput(gradeInput);
      calculate();
    });

    var weightInput = document.createElement("input");
    weightInput.type = "number";
    weightInput.className = "calc-input";
    weightInput.min = "0";
    weightInput.max = "100";
    weightInput.step = "0.01";
    weightInput.inputMode = "decimal";
    weightInput.placeholder = "Auto";
    weightInput.setAttribute("aria-label", "Peso de la actividad");
    weightInput.value = task.weight || "";
    weightInput.addEventListener("input", function () {
      enforcePercentRange(weightInput);
      calculate();
    });
    weightInput.addEventListener("blur", function () {
      normalizeInput(weightInput);
      calculate();
    });

    task.gradeInput = gradeInput;
    task.weightInput = weightInput;

    var removeButton = document.createElement("button");
    removeButton.type = "button";
    removeButton.className = "calc-task-remove";
    removeButton.setAttribute("aria-label", "Eliminar actividad");
    removeButton.innerHTML =
      '<svg width="15" height="15" fill="none" stroke="currentColor" stroke-width="2" viewBox="0 0 24 24" aria-hidden="true"><path stroke-linecap="round" stroke-linejoin="round" d="M6 6l12 12M18 6L6 18"/></svg>';
    removeButton.addEventListener("click", function () {
      tasks = tasks.filter(function (item) {
        return item.id !== task.id;
      });
      row.remove();
      calculate();
    });

    var nameField = makeField("Actividad", nameInput, "calc-task-name");
    row.appendChild(nameField);
    row.appendChild(makeField("Nota", gradeInput));
    row.appendChild(makeField("Peso", weightInput));
    row.appendChild(removeButton);

    return row;
  }

  function addTask() {
    var task = {
      id: "task-" + ++taskSeq,
      name: "",
      grade: "",
      weight: ""
    };

    tasks.push(task);
    els.taskRows.appendChild(createTaskRow(task));
    calculate();
    return task;
  }

  function computeTasks() {
    if (mode === "average") {
      var average = readNumber(els.taskAverage);
      return {
        value: average,
        error: null,
        detail: null
      };
    }

    var rows = tasks
      .map(function (task) {
        return {
          grade: readNumber(task.gradeInput),
          weight: readNumber(task.weightInput)
        };
      })
      .filter(function (row) {
        return row.grade !== null;
      });

    if (rows.length === 0) {
      return {
        value: null,
        error: null,
        detail: { empty: true }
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
        detail: { specified: specified, blankCount: blankCount }
      };
    }

    if (blankCount === 0 && Math.abs(specified - 100) > 0.01) {
      return {
        value: null,
        error:
          "Los pesos deben sumar 100%. Actualmente suman " +
          formatPct(specified) +
          ".",
        detail: { specified: specified, blankCount: blankCount }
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
        detail: null
      };
    }

    return {
      value: weightedSum / totalWeight,
      error: null,
      detail: {
        empty: false,
        specified: specified,
        blankCount: blankCount,
        autoWeight: autoWeight,
        totalWeight: totalWeight
      }
    };
  }

  function renderWeightSummary(result) {
    if (mode === "average") {
      els.weightSummary.hidden = true;
      return;
    }

    if (result.error) {
      els.weightSummary.hidden = false;
      els.weightSummary.classList.add("calc-summary--error");
      els.weightSummary.textContent = result.error;
      return;
    }

    if (!result.detail || result.detail.empty) {
      els.weightSummary.hidden = true;
      els.weightSummary.classList.remove("calc-summary--error");
      els.weightSummary.textContent = "";
      return;
    }

    els.weightSummary.hidden = false;
    els.weightSummary.classList.remove("calc-summary--error");
    els.weightSummary.textContent =
      "Los pesos suman 100%." +
      (result.detail.blankCount > 0
        ? " " +
          formatPct(result.detail.autoWeight) +
          " se reparte automáticamente."
        : "");
  }

  /* ---------------------------------------------------------------------
   * Cálculo principal
   * ------------------------------------------------------------------ */

  function calculate() {
    var p1 = null;
    var p2 = null;
    var p1Value = 0;
    var p2Value = 0;
    var partialRounded = null;
    var hasProcess = false;

    if (sourceMode === "grades") {
      p1 = readNumber(els.p1);
      p2 = readNumber(els.p2);
      hasProcess = p1 !== null || p2 !== null;
      p1Value = p1 === null ? 0 : p1;
      p2Value = p2 === null ? 0 : p2;
      partialRounded = hasProcess
        ? roundHalfUp((p1Value + p2Value) / 2)
        : null;
    }

    var taskResult =
      sourceMode === "grades"
        ? computeTasks()
        : { value: null, error: null };
    var taskRaw = taskResult.value;
    var taskRounded = taskRaw === null ? null : roundHalfUp(taskRaw);

    var pp = null;
    if (sourceMode === "direct") {
      var directPP = readNumber(els.ppDirect);
      hasProcess = directPP !== null;
      if (hasProcess) pp = roundHalfUp(directPP);
    } else if (partialRounded !== null && taskRounded !== null) {
      pp = roundHalfUp(0.5 * partialRounded + 0.5 * taskRounded);
    }

    var attendance = readNumber(els.attendance);
    var finals =
      attendance === null ? null : attendance < 50 ? 0 : attendance < 70 ? 1 : 2;

    var minRec = null;
    if (
      sourceMode === "grades" &&
      taskRounded !== null &&
      pp !== null &&
      taskRounded >= 60 &&
      pp < 60 &&
      attendance !== null &&
      attendance >= 50
    ) {
      var bestPartial = Math.max(p1Value, p2Value);
      for (var candidate = 0; candidate <= 100; candidate += 1) {
        var candidatePartial = roundHalfUp((bestPartial + candidate) / 2);
        var candidatePP = roundHalfUp(
          0.5 * candidatePartial + 0.5 * taskRounded
        );
        if (candidatePP >= 60) {
          minRec = candidate;
          break;
        }
      }
    }

    if (sourceMode === "grades") {
      renderWeightSummary(taskResult);
    }
    updateBreakdown(partialRounded, taskRounded, attendance, pp);
    updatePP(pp);
    updateStatus({
      sourceMode: sourceMode,
      hasProcess: hasProcess,
      taskRounded: taskRounded,
      taskError: taskResult.error,
      pp: pp,
      attendance: attendance,
      finals: finals,
      minRec: minRec,
      p1Value: p1Value,
      p2Value: p2Value
    });
    updateFinalCard(pp, taskRounded, attendance);
  }

  function updateBreakdown(partialRounded, taskRounded, attendance, pp) {
    var direct = sourceMode === "direct";
    els.partialLabel.textContent = direct ? "Proceso" : "Parciales";
    els.partialValue.textContent = direct
      ? pp === null
        ? "--"
        : formatPct(pp)
      : partialRounded === null
        ? "--"
        : formatPct(partialRounded);
    els.taskValue.textContent =
      taskRounded === null ? "--" : formatPct(taskRounded);
    els.attendanceValue.textContent =
      attendance === null ? "--" : formatPct(attendance);
  }

  function updatePP(pp) {
    els.pp.innerHTML =
      (pp === null ? "--" : String(pp)) + "<small>%</small>";
    els.meterFill.style.width =
      (pp === null ? 0 : clamp(pp, 0, 100)) + "%";
  }

  function setStatus(tone, badgeText, title, text, recHtml) {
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
    if (state.taskError) {
      setStatus(
        "danger",
        "Revisá los pesos",
        "Los pesos de las actividades no son válidos",
        state.taskError
      );
      return;
    }

    var missing = [];

    if (!state.hasProcess) {
      missing.push(
        state.sourceMode === "direct"
          ? "tu promedio de proceso"
          : "las notas de los parciales"
      );
    }
    if (state.sourceMode === "grades" && state.taskRounded === null) {
      missing.push("el promedio de tareas");
    }
    if (state.attendance === null) missing.push("la asistencia");

    if (missing.length > 0) {
      setStatus(
        "neutral",
        "Faltan datos",
        "Completá tus notas",
        "Falta ingresar " + missing.join(", ") + "."
      );
      return;
    }

    if (state.sourceMode === "grades" && state.taskRounded < 60) {
      setStatus(
        "danger",
        "Reprobado",
        "Mínimo de tareas",
        "El mínimo es 60% en tareas."
      );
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

    if (state.sourceMode === "direct") {
      setStatus(
        "warning",
        "Recuperatorio",
        "Recuperatorio",
        "Para calcular la nota mínima, cambiá a “Calcular desde notas”."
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

  function updateFinalCard(pp, taskRounded, attendance) {
    var canTakeFinal =
      pp !== null &&
      pp >= 60 &&
      attendance !== null &&
      attendance >= 50 &&
      (sourceMode === "direct" ||
        (taskRounded !== null && taskRounded >= 60));

    if (!canTakeFinal) {
      els.finalCard.hidden = true;
      return;
    }

    els.finalCard.hidden = false;
    els.finalSub.textContent =
      "Mínimo requerido en el examen final para cada nota.";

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

  function setMode(nextMode) {
    mode = nextMode;
    var isAverage = mode === "average";

    els.modeAverage.setAttribute("aria-pressed", String(isAverage));
    els.modeDetail.setAttribute("aria-pressed", String(!isAverage));
    els.averagePanel.hidden = !isAverage;
    els.detailPanel.hidden = isAverage;

    calculate();
  }

  els.modeAverage.addEventListener("click", function () {
    setMode("average");
  });

  els.modeDetail.addEventListener("click", function () {
    setMode("detail");
  });

  els.addTask.addEventListener("click", function () {
    var task = addTask();
    task.gradeInput.focus();
  });

  [els.p1, els.p2, els.ppDirect, els.taskAverage, els.attendance].forEach(
    function (input) {
      input.addEventListener("input", function () {
        enforcePercentRange(input);
        calculate();
      });
      input.addEventListener("blur", function () {
        normalizeInput(input);
        calculate();
      });
    }
  );

  function setSourceMode(nextMode) {
    sourceMode = nextMode;
    var grades = sourceMode === "grades";

    els.sourceGrades.setAttribute("aria-pressed", String(grades));
    els.sourceDirect.setAttribute("aria-pressed", String(!grades));
    els.partialCard.hidden = !grades;
    els.directCard.hidden = grades;
    els.tasksCard.hidden = !grades;
    els.taskBreakdown.hidden = !grades;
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
