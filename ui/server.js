const express = require('express');
const path = require('path');
const app = express();
const port = 3000;

// Serve static files from the current directory
app.use(express.static(__dirname));

// Serve the main HTML file
app.get('/', (req, res) => {
    res.sendFile(path.join(__dirname, 'index.html'));
});

// Health check
app.get('/health', (req, res) => {
    res.json({ status: 'healthy', service: 'polaris-ui', timestamp: new Date().toISOString() });
});

app.listen(port, () => {
    console.log(`🚀 Polaris UI running at http://localhost:${port}`);
    console.log(`📊 Connects to:`);
    console.log(`   • Go Backend: http://localhost:8080`);
    console.log(`   • TypeScript API: http://localhost:8081`);
});