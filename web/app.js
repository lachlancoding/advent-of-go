const yearSel = document.getElementById('year');
const daySel = document.getElementById('day');
const partSel = document.getElementById('part');
const inputEl = document.getElementById('input');
const answerEl = document.getElementById('answer');
const timeEl = document.getElementById('time');
const logsEl = document.getElementById('logs');
const executionIdEl = document.getElementById('executionId');
const statusEl = document.getElementById('status');

// Step navigation elements
const stepControls = document.getElementById('stepControls');
const prevStepBtn = document.getElementById('prevStep');
const nextStepBtn = document.getElementById('nextStep');
const firstStepBtn = document.getElementById('firstStep');
const lastStepBtn = document.getElementById('lastStep');
const currentStepBtn = document.getElementById('currentStep');
const stepInfoEl = document.getElementById('stepInfo');

// State info elements
const stateInfo = document.getElementById('stateInfo');
const currentStepNumEl = document.getElementById('currentStepNum');
const stateNameEl = document.getElementById('stateName');
const stateMessageEl = document.getElementById('stateMessage');
const stateDataEl = document.getElementById('stateData');

// Current execution state
let currentExecution = null;
let currentStep = 0;
let totalSteps = 0;

// WebSocket connection
let ws = null;
let wsReconnectAttempts = 0;
const maxReconnectAttempts = 5;


async function jget(path) {
    const r = await fetch(path);
    if (!r.ok) throw new Error(await r.text());
    return r.json();
}

// WebSocket functions
function connectWebSocket() {
    const protocol = window.location.protocol === 'https:' ? 'wss:' : 'ws:';
    const wsUrl = `${protocol}//${window.location.host}/ws`;
    
    try {
        ws = new WebSocket(wsUrl);
        
        ws.onopen = function() {
            console.log('WebSocket connected');
            wsReconnectAttempts = 0;
        };
        
        ws.onmessage = function(event) {
            try {
                const message = JSON.parse(event.data);
                handleWebSocketMessage(message);
            } catch (error) {
                console.error('Error parsing WebSocket message:', error);
            }
        };
        
        ws.onclose = function() {
            console.log('WebSocket disconnected');
            ws = null;
            
            // Attempt to reconnect
            if (wsReconnectAttempts < maxReconnectAttempts) {
                wsReconnectAttempts++;
                console.log(`Attempting to reconnect (${wsReconnectAttempts}/${maxReconnectAttempts})...`);
                setTimeout(connectWebSocket, 2000 * wsReconnectAttempts);
            }
        };
        
        ws.onerror = function(error) {
            console.error('WebSocket error:', error);
        };
        
    } catch (error) {
        console.error('Failed to create WebSocket connection:', error);
    }
}

function handleWebSocketMessage(message) {
    console.log('WebSocket message received:', message);
    
    switch (message.type) {
        case 'connected':
            console.log('WebSocket connection established');
            break;
            
        case 'job_status':
            handleJobStatusUpdate(message);
            break;
            
        default:
            console.log('Unknown WebSocket message type:', message.type);
    }
}

function handleJobStatusUpdate(message) {
    // Only handle updates for the current execution
    if (currentExecution && message.execution_id === currentExecution) {
        console.log('Job status update for current execution:', message);
        
        // Update status display
        if (message.status === 'complete') {
            statusEl.textContent = 'Complete';
            timeEl.textContent = 'Completed';
        } else if (message.status === 'failed') {
            statusEl.textContent = 'Failed';
            timeEl.textContent = 'Failed';
        } else if (message.status === 'running') {
            statusEl.textContent = 'Running';
            timeEl.textContent = 'Running...';
        }
        
        // Update step controls if we have states
        if (message.total_steps > 0) {
            totalSteps = message.total_steps;
            stepControls.style.display = 'block';
            stateInfo.style.display = 'block';
            updateStepControls();
            loadCurrentStep();
        }
        
        // Update answer if complete
        if (message.complete && message.answer) {
            answerEl.textContent = message.answer;
        }
        
        // Update logs if available
        if (message.logs) {
            logsEl.textContent = message.logs;
        }
        
        // Show error if failed
        if (message.error) {
            logsEl.textContent = `Error: ${message.error}`;
        }
    }
}


(async function init(){
    const years = await jget('/api/years');
    console.log("found years", years)
    for (const y of years) {
        const opt = document.createElement('option'); opt.value = y; opt.textContent = y; yearSel.appendChild(opt);
    }
    if (years.length) { yearSel.value = years[years.length-1]; await loadDays(); }
    
    // Initialize WebSocket connection
    connectWebSocket();
})();


yearSel.addEventListener('change', loadDays);
async function loadDays(){
    daySel.innerHTML = '';
    const y = yearSel.value;
    const days = await jget(`/api/years/${y}/days`);
    for (const d of days) { const o = document.createElement('option'); o.value=d; o.textContent=d; daySel.appendChild(o); }
}


document.getElementById('loadInput').addEventListener('click', async ()=>{
    const y = yearSel.value, d = daySel.value;
    const r = await fetch(`/api/input?year=${y}&day=${d}`);
    if (!r.ok) { alert('Input fetch failed: '+await r.text()); return; }
    inputEl.value = await r.text();
});


document.getElementById('run').addEventListener('click', async ()=>{
    answerEl.textContent='…'; timeEl.textContent='…'; logsEl.textContent='';
    executionIdEl.textContent='…'; statusEl.textContent='…';
    
    const body = { year: +yearSel.value, day: +daySel.value, part: +partSel.value, input: inputEl.value.trim() };
    const r = await fetch('/api/run', { method:'POST', headers:{'Content-Type':'application/json'}, body: JSON.stringify(body)});
    const data = await r.json().catch(()=>({error:'bad json'}));
    if (!r.ok) { alert(data.error || 'Run failed'); return; }
    
    // Store execution info
    currentExecution = data.execution_id;
    totalSteps = data.total_states;
    console.log("Total Steps: ", totalSteps);
    currentStep = 0;
    
    // Update UI
    answerEl.textContent = data.answer || '—';
    timeEl.textContent = 'Running...';
    logsEl.textContent = data.logs || '';
    executionIdEl.textContent = data.execution_id;
    statusEl.textContent = data.complete ? 'Complete' : 'Running';
    
    // Show step controls if we have states
    if (totalSteps > 0) {
        stepControls.style.display = 'block';
        stateInfo.style.display = 'block';
        updateStepControls();
        loadCurrentStep();
    } else {
        // If no states initially, set up a timeout to check for updates
        setTimeout(() => {
            if (currentExecution && totalSteps === 0) {
                console.log('Job running for 30+ seconds, checking for updates...');
                // The WebSocket will handle updates, but we can also poll if needed
                checkJobStatus();
            }
        }, 30000);
    }
});

// Function to check job status (fallback if WebSocket fails)
async function checkJobStatus() {
    if (!currentExecution) return;
    
    try {
        const data = await jget(`/api/step?id=${currentExecution}`);
        
        // Update UI with current status
        if (data.complete) {
            statusEl.textContent = 'Complete';
            timeEl.textContent = 'Completed';
            if (data.answer) {
                answerEl.textContent = data.answer;
            }
        } else {
            statusEl.textContent = 'Running';
            timeEl.textContent = 'Running...';
        }
        
        // Update step controls if we now have states
        if (data.total_states > 0 && totalSteps === 0) {
            totalSteps = data.total_states;
            stepControls.style.display = 'block';
            stateInfo.style.display = 'block';
            updateStepControls();
            loadCurrentStep();
        }
        
    } catch (error) {
        console.error('Failed to check job status:', error);
    }
}

// Step navigation functions
async function loadStep(step) {
    if (!currentExecution) return;
    
    try {
        const url = step === -1 ? `/api/step?id=${currentExecution}` : `/api/step?id=${currentExecution}&step=${step}`;
        const data = await jget(url);
        
        currentStepNumEl.textContent = parseInt(data.step) + 1;
        stateNameEl.textContent = data.name;
        stateMessageEl.textContent = data.message || '—';
        stateDataEl.textContent = JSON.stringify(data.data, null, 2);
        
        // Update status if execution is complete
        if (data.complete) {
            statusEl.textContent = 'Complete';
        }
        
    } catch (error) {
        console.error('Failed to load step:', error);
        alert('Failed to load step: ' + error.message);
    }
}

async function loadCurrentStep() {
    await loadStep(currentStep);
}

function updateStepControls() {
    // Update step info
    stepInfoEl.textContent = `Step ${currentStep + 1} of ${totalSteps}`;
    
    // Update button states
    prevStepBtn.disabled = currentStep <= 0;
    nextStepBtn.disabled = currentStep >= totalSteps - 1;
    firstStepBtn.disabled = currentStep <= 0;
    lastStepBtn.disabled = currentStep >= totalSteps - 1;
    currentStepBtn.disabled = false;
}

// Step navigation event listeners
prevStepBtn.addEventListener('click', () => {
    if (currentStep > 0) {
        currentStep--;
        updateStepControls();
        loadCurrentStep();
    }
});

nextStepBtn.addEventListener('click', () => {
    if (currentStep < totalSteps - 1) {
        currentStep++;
        updateStepControls();
        loadCurrentStep();
    }
});

firstStepBtn.addEventListener('click', () => {
    currentStep = 0;
    updateStepControls();
    loadCurrentStep();
});

lastStepBtn.addEventListener('click', () => {
    currentStep = totalSteps - 1;
    updateStepControls();
    loadCurrentStep();
});

currentStepBtn.addEventListener('click', () => {
    loadStep(-1); // Load current step
});