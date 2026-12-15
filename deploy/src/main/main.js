'use strict';
// Portable deployment app: starts the local API on 127.0.0.1 with a per-launch token and opens one window.
const { app, BrowserWindow, shell, Menu } = require('electron');
const path = require('path');
const { createServer } = require('../server/server');

let srv;

function resourcesDir() {
  return app.isPackaged ? process.resourcesPath : path.join(__dirname, '..', '..', 'resources');
}

// A portable copy keeps its data beside the executable so it can travel on a USB drive.
function dataDir() {
  const portable = process.env.PORTABLE_EXECUTABLE_DIR;
  return portable ? path.join(portable, 'Material AWS Nuke Deploy data') : path.join(app.getPath('userData'), 'data');
}

async function start() {
  srv = createServer({ dataDir: dataDir(), sourceDir: path.join(resourcesDir(), 'source'), saveDir: app.getPath('downloads'), version: app.getVersion() });
  await new Promise((resolve) => srv.server.listen(0, '127.0.0.1', resolve));
  const port = srv.server.address().port;
  const win = new BrowserWindow({
    width: 1360, height: 900, minWidth: 1000, minHeight: 680, backgroundColor: '#07060c', title: 'Material AWS Nuke Deploy', show: false,
    webPreferences: { preload: path.join(__dirname, 'preload.js'), contextIsolation: true, sandbox: true, nodeIntegration: false },
  });
  win.once('ready-to-show', () => win.show());
  win.webContents.setWindowOpenHandler(({ url }) => { if (/^https?:\/\//.test(url)) shell.openExternal(url); return { action: 'deny' }; });
  win.webContents.on('will-navigate', (e, url) => { if (!url.startsWith(`http://127.0.0.1:${port}/`)) e.preventDefault(); });
  await win.loadURL(`http://127.0.0.1:${port}/#t=${srv.appToken}`);
}

Menu.setApplicationMenu(null);
app.whenReady().then(start);
app.on('window-all-closed', () => app.quit());
