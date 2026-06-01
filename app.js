// CSS color mapping for node statuses
const colorMap = {
    'Infected': '#ec3d41',
    'Healthy': '#928CB4',
    'Offline': '#b78d4a',
    'Protected' : '#F1D445'
};

// Stroke styles for connections
const strokeStyles = {
    routerConnection: {
        color: '#323262',
        width: 4
    },
    infectedConnection: {
        color: '#85315A',
        width: 6
    },
    parentChildConnection: {
        color: 'transparent',
        width: 1
    }
};

// Store display dimensions
let canvasDisplayWidth = 800;
let canvasDisplayHeight = 600;

// Handle canvas resizing
function resizeCanvas() {
    const canvas = document.getElementById('network-canvas');
    const container = document.getElementById('canvas-container');
    
    if (canvas && container) {
        const dpr = window.devicePixelRatio || 1;
        const width = container.clientWidth;
        const height = container.clientHeight - 40;
        
        // Store display dimensions for use in rendering
        canvasDisplayWidth = width;
        canvasDisplayHeight = height;
        
        // Set the canvas resolution
        canvas.width = width * dpr;
        canvas.height = height * dpr;
        
        // Scale the context to match device pixel ratio
        const ctx = canvas.getContext('2d');
        ctx.scale(dpr, dpr);
        
        // Set CSS size to match container
        canvas.style.width = width + 'px';
        canvas.style.height = height + 'px';
    }
}

// Resize canvas on window resize
window.addEventListener('resize', resizeCanvas);

// Initial canvas sizing
resizeCanvas();

function renderNetwork(network) {
    // canvas initialisation to render on
    const canvas = document.getElementById('network-canvas');
    if (!canvas) {
        console.error("Canvas not found");
        return;
    }
    const ctx = canvas.getContext('2d');

    // clear canvas before next frame
    ctx.clearRect(0, 0, canvasDisplayWidth, canvasDisplayHeight);

    // Use minimum dimension to keep circular layouts circular
    const minDim = Math.min(canvasDisplayWidth, canvasDisplayHeight);
    const offsetX = (canvasDisplayWidth - minDim) / 2;
    const offsetY = (canvasDisplayHeight - minDim) / 2;

    const getX = (val) => val * minDim + offsetX;
    const getY = (val) => val * minDim + offsetY;

    // Scale nodes based on canvas size - smaller nodes for larger screens
    const sizeScale = minDim > 1200 ? 0.75 : 1;

    // Track drawn edges to avoid duplicates
    const drawnEdges = new Set();

    // Draw router lines
    for (const id in network.nodes) {
        const node = network.nodes[id];

        if (node.parent_id === 0 && network.edges[id]) {
            for (const targetId of network.edges[id]) {                
                if (network.nodes[targetId].parent_id === 0) {
                    // key for the edge looks like '2-3'
                    const edgeKey = [id, targetId].sort().join('-');
                    // only draw the edge if not yet present
                    if (!drawnEdges.has(edgeKey)) {
                        const targetNode = network.nodes[targetId];
                        ctx.beginPath();
                        ctx.moveTo(getX(node.x), getY(node.y));
                        ctx.lineTo(getX(targetNode.x), getY(targetNode.y));
                        if (network.infected_edges && network.infected_edges[edgeKey]) {
                            ctx.strokeStyle = strokeStyles.infectedConnection.color;
                        }
                        else {
                            ctx.strokeStyle = strokeStyles.routerConnection.color;
                        }
                        ctx.lineWidth = strokeStyles.routerConnection.width;
                        ctx.stroke();
                        
                        // Mark this edge as processed
                        drawnEdges.add(edgeKey);
                    }
                }
            }
        }
    }

    // Draw infected lines between nodes and router
    for (const id in network.nodes) {
        const node = network.nodes[id];

        if (node.parent_id !== 0) {
            const parent = network.nodes[node.parent_id];
            
            // Only draw connection if both parent and node are infected
            if (node.status === 'Infected' && parent.status === 'Infected') {
                ctx.beginPath();
                ctx.moveTo(getX(node.x), getY(node.y));
                ctx.lineTo(getX(parent.x), getY(parent.y));
                ctx.strokeStyle = strokeStyles.infectedConnection.color;
                ctx.lineWidth = strokeStyles.infectedConnection.width;
                ctx.stroke();
            }
        }
    }

    // Draw all nodes
    for (const id in network.nodes) {
        const node = network.nodes[id];

        if (node.parent_id === 0) {
            drawHexagon(ctx, getX(node.x), getY(node.y), 1.5 * node.size * minDim * sizeScale, node.status);
        }
        else {
            ctx.beginPath();
            ctx.arc(getX(node.x), getY(node.y), node.size * minDim * sizeScale, 0, Math.PI * 2);
            ctx.fillStyle = colorMap[node.status] || '#9197a6';
            ctx.fill();
        }
    }    
}

// add hexagons on canvas
function drawHexagon(ctx, x, y, radius, status) {
    ctx.beginPath();
    for (let i = 0; i < 6; i++) {
        const angle = (Math.PI / 3) * i + (Math.PI / 6);  // Add Math.PI/3 to rotate 60 degrees
        const hx = x + radius * Math.cos(angle);
        const hy = y + radius * Math.sin(angle);
        if (i === 0) {
            ctx.moveTo(hx, hy);
        } else {
            ctx.lineTo(hx, hy);
        }
    }
    ctx.closePath();

    switch (status) {
        case 'Protected':
            ctx.fillStyle = colorMap[status];
            ctx.strokeStyle = colorMap[status];
            break;
        case 'Infected':
            ctx.fillStyle = colorMap[status];
            ctx.strokeStyle = 'white';
            break;
        default:
            ctx.fillStyle = '#1a1c4d';
            ctx.strokeStyle = colorMap[status];
    }
    ctx.lineWidth = 3.5;
    ctx.fill();
    ctx.stroke();
}

async function update() {
    try {
        // await the response
        const response = await fetch('http://localhost:8080/api/network');
        if (!response.ok) {
            throw new Error(`Response status: ${response.status}`);
        }
        // await for the parsing to json
        const result = await response.json();
        
        renderNetwork(result);
    } catch(error) {
        console.error(error.message);
    }
}

// refresh the JSON responses every 1 second
setInterval(update, 1000);
