'use strict';
// Desktop entry: starts the local server on 127.0.0.1 with a per-launch token and opens the window.
const { app, BrowserWindow, shell, Menu } = require('electron');
const path = require('path');
const { createServer } = require('../server/server');

let win;
let srv;

function resourcesDir() {
  return app.isPackaged ? process.resourcesPath : path.join(__dirname, '..', '..', 'resources');
}

async function start() {
  const dataDir = path.join(app.getPath('userData'), 'data');
  srv = createServer({ mode: 'desktop', dataDir, resourcesDir: resourcesDir(), version: app.getVersion() });
  await new Promise((resolve) => srv.server.listen(0, '127.0.0.1', resolve));
  const port = srv.server.address().port;
  win = new BrowserWindow({
    width: 1440,
    height: 940,
    minWidth: 1100,
    minHeight: 720,
    backgroundColor: '#07060c',
    title: 'Material AWS Nuke',
    show: false,
    webPreferences: { preload: path.join(__dirname, 'preload.js'), contextIsolation: true, sandbox: true, nodeIntegration: false },
  });
  win.once('ready-to-show', () => win.show());
  // Links to AWS sign-in pages open in the user's browser, never inside the app.
  win.webContents.setWindowOpenHandler(({ url }) => { if (/^https:\/\//.test(url)) shell.openExternal(url); return { action: 'deny' }; });
  win.webContents.on('will-navigate', (e, url) => { if (!url.startsWith(`http://127.0.0.1:${port}/`)) e.preventDefault(); });
  await win.loadURL(`http://127.0.0.1:${port}/#t=${srv.appToken}`);
}

Menu.setApplicationMenu(null);
app.whenReady().then(start);
app.on('window-all-closed', () => {
  for (const { run } of srv ? srv.runs.values() : []) if (run.status === 'running') run.stop();
  app.quit();
});
