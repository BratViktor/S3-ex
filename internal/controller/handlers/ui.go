package handlers

const uiHTML = `<!DOCTYPE html>
<html>
<head>
    <title>S3 Image Processor</title>
    <style>
        body { font-family: Arial, sans-serif; margin: 40px; background: #f5f5f5; }
        .container { max-width: 800px; margin: 0 auto; }
        h1 { color: #333; }
        button { padding: 12px 24px; margin: 5px; font-size: 16px; cursor: pointer; background: #007bff; color: white; border: none; border-radius: 4px; }
        button:hover { background: #0056b3; }
        pre { background: #fff; padding: 15px; border-radius: 5px; overflow-x: auto; border: 1px solid #ddd; }
        .status { margin-top: 20px; }
        .footer { margin-top: 30px; font-size: 12px; color: #666; text-align: center; }
    </style>
</head>
<body>
    <div class="container">
        <h1>🖼️ S3 Image Processor</h1>
        <p>MinIO S3 compatible storage with Go + Clean Architecture</p>
        <div>
            <button onclick="upload()">📤 1. Upload & Compress Images</button>
            <button onclick="list()">📋 2. List Images in S3</button>
            <button onclick="move()">🚚 3. Move to Processed Folder</button>
        </div>
        <div class="status">
            <h3>Result:</h3>
            <pre id="output">Click a button...</pre>
        </div>
        <div class="footer">
            <p>Images from ./images/ folder | Compressed to 1024px width | Uploaded to MinIO bucket</p>
        </div>
    </div>
    <script>
        async function upload() {
            document.getElementById('output').innerHTML = 'Loading...';
            const res = await fetch('/api/upload', {method: 'POST'});
            const data = await res.json();
            document.getElementById('output').innerHTML = JSON.stringify(data, null, 2);
        }
        async function list() {
            document.getElementById('output').innerHTML = 'Loading...';
            const res = await fetch('/api/list');
            const data = await res.json();
            document.getElementById('output').innerHTML = JSON.stringify(data, null, 2);
        }
        async function move() {
            document.getElementById('output').innerHTML = 'Loading...';
            const res = await fetch('/api/move', {method: 'POST'});
            const data = await res.json();
            document.getElementById('output').innerHTML = JSON.stringify(data, null, 2);
        }
    </script>
</body>
</html>`
