'use strict';
// Runs the deployment app in a browser without Electron: node src/server/web.js, then open the printed address.
const path = require('path');
const os = require('os');
const { createServer } = require('./server');

const dataDir = process.env.DATA_DIR || path.join(os.homedir(), '.material-aws-nuke-deploy');
const srv = createServer({ dataDir, sourceDir: path.join(__dirname, '..', '..', 'resources', 'source'), saveDir: os.homedir(), version: require('../../package.json').version });
const port = Number(process.env.PORT || 8750);
srv.server.on('error', (err) => {
  console.error(err.code === 'EADDRINUSE' ? `Port ${port} is in use. Set PORT to another port and try again.` : err.message);
  process.exit(1);
});
srv.server.listen(port, '127.0.0.1', () => {
  console.log(`Material AWS Nuke Deploy: http://127.0.0.1:${port}/#t=${srv.appToken}`);
});
