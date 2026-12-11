'use strict';
const fs=require('node:fs'),path=require('node:path'),{spawnSync}=require('node:child_process'),os=require('node:os');
const root=__dirname, web=path.dirname(root), env={...process.env}, win=process.platform==='win32';
const run=(cmd,args,cwd=root)=>{console.log('> '+cmd+' '+args.join(' '));const batch=win&&/\.(cmd|bat)$/i.test(cmd);const r=spawnSync(batch?'cmd.exe':cmd,batch?['/d','/s','/c',cmd+' '+args.join(' ')]:args,{cwd,env,stdio:'inherit'});if(r.error||r.status!==0)throw r.error||new Error('Failed '+cmd+' ('+r.status+')')};
(async()=>{
const sdk=[env.ANDROID_HOME,env.ANDROID_SDK_ROOT,env.LOCALAPPDATA&&path.join(env.LOCALAPPDATA,'Android','Sdk'),path.join(os.homedir(),'Android','Sdk')].find(p=>p&&fs.existsSync(path.join(p,'platforms','android-36','android.jar')));if(!sdk)throw new Error('Android SDK 36 is required');
env.ANDROID_HOME=env.ANDROID_SDK_ROOT=sdk;
const www=path.join(root,'www');fs.mkdirSync(www,{recursive:true});for(const f of ['index.html','manifest.webmanifest','sw.js','icon192.png','icon512.png'])fs.copyFileSync(path.join(web,f),path.join(www,f));
if(fs.existsSync(path.join(web,'dish-photos.json')))fs.copyFileSync(path.join(web,'dish-photos.json'),path.join(www,'dish-photos.json'));if(fs.existsSync(path.join(web,'dish-photos')))fs.cpSync(path.join(web,'dish-photos'),path.join(www,'dish-photos'),{recursive:true});
run(win?'npm.cmd':'npm',['install','--no-audit','--no-fund']);
const ocr=path.join(www,'ocr');for(const d of ['core','lang'])fs.mkdirSync(path.join(ocr,d),{recursive:true});
for(const name of ['tesseract.min.js','worker.min.js'])fs.copyFileSync(path.join(root,'node_modules','tesseract.js','dist',name),path.join(ocr,name));
const core=path.join(root,'node_modules','tesseract.js-core');for(const name of fs.readdirSync(core))if(/\.wasm(?:\.js)?$/.test(name)||/license/i.test(name))fs.copyFileSync(path.join(core,name),path.join(ocr,'core',name));
const zlib=require('node:zlib');
for(const lang of ['rus','eng']){const f=path.join(ocr,'lang',lang+'.traineddata.gz');if(!fs.existsSync(f)){const url='https://raw.githubusercontent.com/tesseract-ocr/tessdata_fast/main/'+lang+'.traineddata';const r=await fetch(url);if(!r.ok)throw new Error('OCR model '+lang+': '+r.status);fs.writeFileSync(f,zlib.gzipSync(Buffer.from(await r.arrayBuffer())))}}
const license=await fetch('https://raw.githubusercontent.com/tesseract-ocr/tessdata_fast/main/LICENSE');if(license.ok)fs.writeFileSync(path.join(ocr,'lang','LICENSE'),await license.text());
const cap=path.join(root,'node_modules','@capacitor','cli','bin','capacitor'),android=path.join(root,'android');
if(!fs.existsSync(path.join(android,'gradlew')))run(process.execPath,[cap,'add','android']);
run(process.execPath,[cap,'sync','android']);
const app=path.join(android,'app'),res=path.join(app,'src','main','res'),mf=path.join(app,'src','main','AndroidManifest.xml');
let m=fs.readFileSync(mf,'utf8').replace(/android:allowBackup="[^"]+"/,'android:allowBackup="false"');
for(const den of ['mdpi','hdpi','xhdpi','xxhdpi','xxxhdpi']){const p=path.join(res,'mipmap-'+den);fs.mkdirSync(p,{recursive:true});fs.copyFileSync(path.join(web,'icon192.png'),path.join(p,'budget_icon.png'))}
m=m.replace(/android:icon="[^"]+"/,'android:icon="@mipmap/budget_icon"').replace(/android:roundIcon="[^"]+"/,'android:roundIcon="@mipmap/budget_icon"');
if(!m.includes('android.intent.action.SEND'))m=m.replace('</activity>','<intent-filter><action android:name="android.intent.action.SEND"/><category android:name="android.intent.category.DEFAULT"/><data android:mimeType="text/plain"/><data android:mimeType="image/*"/></intent-filter></activity>');
for(const perm of ['ACCESS_COARSE_LOCATION','ACCESS_FINE_LOCATION','POST_NOTIFICATIONS','SCHEDULE_EXACT_ALARM'])if(!m.includes('android.permission.'+perm))m=m.replace('</manifest>','<uses-permission android:name="android.permission.'+perm+'"/></manifest>');
fs.writeFileSync(mf,m);
const raw=path.join(res,'raw');fs.mkdirSync(raw,{recursive:true});const rate=22050,n=Math.floor(rate*.65),wav=Buffer.alloc(44+n*2);wav.write('RIFF',0);wav.writeUInt32LE(wav.length-8,4);wav.write('WAVEfmt ',8);wav.writeUInt32LE(16,16);wav.writeUInt16LE(1,20);wav.writeUInt16LE(1,22);wav.writeUInt32LE(rate,24);wav.writeUInt32LE(rate*2,28);wav.writeUInt16LE(2,32);wav.writeUInt16LE(16,34);wav.write('data',36);wav.writeUInt32LE(n*2,40);for(let i=0;i<n;i++){const t=i/rate,e=Math.min(1,t*70)*Math.exp(-6*t);wav.writeInt16LE(Math.round(11500*e*(Math.sin(2*Math.PI*660*t)*.65+Math.sin(2*Math.PI*880*t)*.35)),44+i*2)}fs.writeFileSync(path.join(raw,'budget_chime.wav'),wav);
const javaDir=path.join(app,'src','main','java','ru','moybudget','app');fs.mkdirSync(javaDir,{recursive:true});fs.cpSync(path.join(root,'native'),javaDir,{recursive:true});
const gradle=path.join(app,'build.gradle');fs.writeFileSync(gradle,fs.readFileSync(gradle,'utf8').replace(/\bversionCode\s+\d+/,'versionCode 9').replace(/\bversionName\s+["'][^"']+["']/,'versionName "5.2.0"'));
fs.writeFileSync(path.join(android,'local.properties'),'sdk.dir='+sdk.replace(/\\/g,'/').replace(/:/g,'\\:')+'\n');if(!win)fs.chmodSync(path.join(android,'gradlew'),0o755);
run(win?'gradlew.bat':'./gradlew',['assembleDebug','--console=plain'],android);
const out=path.join(root,'OUTPUT');fs.mkdirSync(out,{recursive:true});fs.copyFileSync(path.join(app,'build','outputs','apk','debug','app-debug.apk'),path.join(out,'MoyBudget-5.2-Android.apk'));console.log('APK ready');
})().catch(e=>{console.error(e);process.exitCode=1});
