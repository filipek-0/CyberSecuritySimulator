function renderNetwork(network) {
    // canvas initialisation to render on
    const canvas = document.getElementById('network-canvas');
    if (!canvas) {
        console.error("Canvas not found");
        return;
    }
    const ctx = canvas.getContext('2d');

    // clear canvas before next frame
    ctx.clearRect(0,0,canvas.width, canvas.height);

    const getX = (val) => val * canvas.width;
    const getY = (val) => val * canvas.height;

    // Track drawn edges to avoid duplicates
    const drawnEdges = new Set();

    // Draw router lines
    for (const id in network.nodes) {
        const node = network.nodes[id];

        if (node.parent_id === 0 && network.edges[id]) {
            for (const targetId of network.edges[id]) {
                // key for the edge looks like '2-3'
                const edgeKey = [id, targetId].sort().join('-');
                // only draw the edge if not yet present
                if (!drawnEdges.has(edgeKey)) {
                    const targetNode = network.nodes[targetId];
                    ctx.beginPath();
                    ctx.moveTo(getX(node.x), getY(node.y));
                    ctx.lineTo(getX(targetNode.x), getY(targetNode.y));
                    ctx.strokeStyle = "gray"; 
                    ctx.strokeWidth = 4;
                    ctx.stroke();
                    
                    // Mark this edge as processed
                    drawnEdges.add(edgeKey);
                }
            }
        }
    }
    // Draw the other lines
    for (const id in network.nodes) {
        const node = network.nodes[id];

        if (node.parent_id !== 0) {
            const parent = network.nodes[node.parent_id];
            ctx.beginPath();
            ctx.moveTo(getX(node.x), getY(node.y));
            ctx.lineTo(getX(parent.x), getY(parent.y));
            ctx.strokeStyle = "blue"; 
            ctx.lineWidth = 2;        
            ctx.stroke();
        }
    }

    // Draw all circles
    for (const id in network.nodes) {
        const node = network.nodes[id];

        ctx.beginPath();
        ctx.arc(getX(node.x),getY(node.y), node.size * canvas.width, 0, Math.PI *2);
        ctx.fillStyle = node.status === "Infected" ? 'red' : 'green';
        ctx.fill();
    }
    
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
setInterval(update, 5000);
