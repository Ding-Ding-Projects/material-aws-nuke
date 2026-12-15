'use strict';
const { contextBridge } = require('electron');
contextBridge.exposeInMainWorld('materialDeploy', { desktop: true, platform: process.platform });
