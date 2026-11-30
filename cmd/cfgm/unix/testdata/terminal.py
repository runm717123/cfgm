import os,sys,pty,fcntl,termios,struct,time,select,signal
binary,home,editor,scenario,catalog=sys.argv[1:]
env=dict(os.environ,HOME=home,XDG_CONFIG_HOME=os.path.join(home,'.config'),VISUAL=editor,TERM='xterm-256color')
if scenario in ('failure','open-config-failure'):env['VISUAL']=os.path.join(home,'no such editor')
if scenario=='browse':
 os.makedirs(os.path.join(home,'.config','nvim'))
 open(os.path.join(home,'.config','nvim','init.lua'),'w').write('return {neovim_contents=true}\n')
if scenario=='discovery':
 os.makedirs(os.path.join(home,'.config','unregistered'))
 open(os.path.join(home,'.config','unregistered','settings.toml'),'w').write("value = 'unknown_original'\n")
 open(os.path.join(home,'.neovimconfig'),'w').write("value = 'standalone_value'\n")
if scenario=='search':
 open(os.path.join(home,'.codex','config.toml'),'w').write("name = 'before'\nmodel = 'gpt-5'\n")
 os.makedirs(os.path.join(home,'.config','opencode'))
 open(os.path.join(home,'.config','opencode','settings.json'),'w').write('{\n  "theme": "dark",\n  "model": "provider/model-a",\n  "small_model": "provider/model-b"\n}\n')
 os.makedirs(os.path.join(home,'.config','late-tool'))
 open(os.path.join(home,'.config','late-tool','settings.toml'),'w').write('padding = true\n'*5000+'preceding_context_marker = true\nlate_needle = true\n')
existing_catalog=b'applications: []\n# preserve this existing file\n'
if scenario=='open-config-existing':
 os.makedirs(os.path.dirname(catalog),exist_ok=True)
 open(catalog,'wb').write(existing_catalog)
pid,master=pty.fork()
if pid==0:
 os.chdir(home)
 os.execve(binary,[binary],env)
fcntl.ioctl(master,termios.TIOCSWINSZ,struct.pack('HHHH',40,140,0,0))
transcript=b''
def wait_for(token,timeout=5):
 global transcript
 data=b'';deadline=time.monotonic()+timeout
 while time.monotonic()<deadline:
  ready,_,_=select.select([master],[],[],0.05)
  if ready:
   try: chunk=os.read(master,65536)
   except OSError: break
   transcript+=chunk;data+=chunk
   if b'\x1b[6n' in chunk: os.write(master,b'\x1b[1;1R')
   if b'\x1b[c' in chunk: os.write(master,b'\x1b[?1;2c')
   if token in data:return
 raise AssertionError('missing '+repr(token)+' output='+repr(transcript[-12000:]))
try:
 wait_for(b'Ctrl+O config')
 os.write(master,b'/codex');wait_for(b'> ~/.codex/config.toml')
 os.write(master,b'\r')
 wait_for(b'before')
 os.write(master,b'\x1b');time.sleep(.1)
 path=os.path.join(home,'.codex','config.toml')
 original=open(path,'rb').read()
 if scenario=='editor':
  os.write(master,b'e');wait_for(b'editor_saved')
  assert open(path).read()=="name = 'editor_saved'\n"
 elif scenario=='discovery':
  os.write(master,b'/unregistered');wait_for(b'> ~/.config/unregistered/settings.toml')
  os.write(master,b'\r');wait_for(b'unknown_original')
  os.write(master,b'\x1b');time.sleep(.1)
  os.makedirs(os.path.join(home,'.config','another-unregistered'))
  open(os.path.join(home,'.config','another-unregistered','settings.yaml'),'w').write('value: newly_found\n')
  os.write(master,b'r');time.sleep(.1)
  os.write(master,b'/another-unregistered');wait_for(b'> ~/.config/another-unregistered/settings.yaml')
  os.write(master,b'\r');wait_for(b'newly_found')
  os.write(master,b'\x1b');time.sleep(.1)
  os.write(master,b'/neovimconfig');wait_for(b'> ~/.neovimconfig')
  os.write(master,b'\r');wait_for(b'standalone_value')
  os.write(master,b'\x1b');time.sleep(.1)
 elif scenario=='search':
  os.write(master,b'/model');wait_for(b'0 files found')
  os.write(master,b'\t');wait_for(b'3 matching lines')
  os.write(master,b'\x1b[B');wait_for(b'"theme"')
  selected=os.path.join(home,'.config','opencode','settings.json')
  content=open(selected).read().replace('"dark"','"watch_refreshed"')
  open(selected,'w').write(content);wait_for(b'watch_refreshed',1.95)
  os.write(master,b'\x05');wait_for(b'1 matching lines')
  assert open(selected).read()=="name = 'editor_saved'\n"
  assert open(path,'rb').read()==original
  os.write(master,b'\x1b');time.sleep(.1)
  os.write(master,b'/late_needle');wait_for(b'0 files found')
  os.write(master,b'\t');wait_for(b'preceding_context_marker')
  assert b'5002' in transcript[-12000:]
  os.write(master,b'\x1b');time.sleep(.1)
  os.write(master,b'/[');wait_for(b'Invalid regex')
  os.write(master,b'\x1b');time.sleep(.1)
 elif scenario=='open-config-failure':
  os.write(master,b'\x0f');wait_for(b'Editor failed')
  assert 'applications: []' in open(catalog).read()
  os.write(master,b'\x1b');time.sleep(.1)
 elif scenario in ('open-config-new','open-config-existing'):
  os.write(master,b'\x0f');wait_for(b'Refreshing discovery')
  assert open(catalog+'.opened').read()==catalog
  before=open(catalog+'.before','rb').read()
  if scenario=='open-config-existing':assert before==existing_catalog
  else:assert b'replace_paths' in before and b'applications: []' in before
  assert 'saved by config editor' in open(catalog).read()
  os.write(master,b'\x0b');wait_for(b'Keyboard shortcuts')
  os.write(master,b'\x1b[F');wait_for(b'Ctrl+S')
  os.write(master,b'\x1b');time.sleep(.1)
  os.write(master,b'\r');time.sleep(.1)
 elif scenario=='nosave':
  os.write(master,b'e');wait_for(b'before')
 elif scenario=='browse':
  os.write(master,b'/nvim');wait_for(b'> ~/.config/nvim/init.lua')
  os.write(master,b'\r');wait_for(b'neovim_contents')
  fcntl.ioctl(master,termios.TIOCSWINSZ,struct.pack('HHHH',20,60,0,0));os.kill(pid,signal.SIGWINCH);wait_for(b'2 Files')
  for key,title in [(b'1',b'1 Applications'),(b'3',b'3 Preview'),(b'2',b'2 Files')]:
   os.write(master,key);wait_for(title)
  fcntl.ioctl(master,termios.TIOCSWINSZ,struct.pack('HHHH',3,20,0,0));os.kill(pid,signal.SIGWINCH);wait_for(b'Resize terminal')
  fcntl.ioctl(master,termios.TIOCSWINSZ,struct.pack('HHHH',40,140,0,0));os.kill(pid,signal.SIGWINCH);wait_for(b'neovim_contents')
 elif scenario=='catalog':
  custom=os.path.join(home,'custom file.toml');open(custom,'w').write('unchanged\n')
  os.write(master,b'c');wait_for(b'No registrations')
  os.write(master,b'a');wait_for(b'Ctrl+B built-in/custom')
  os.write(master,('custom-q\tTool/q\t'+custom).encode());os.write(master,b'\x13');wait_for(b'Refreshing discovery')
  raw=open(catalog).read()
  assert 'custom-q' in raw and 'Tool/q' in raw and custom in raw,raw
  assert open(custom).read()=='unchanged\n'
  os.write(master,b'\x1b');time.sleep(.1);os.write(master,b'\x1b');time.sleep(.1)
 elif scenario in ('failure','open-config-failure'):
  before=open(path,'rb').read()
  os.write(master,b'e');wait_for(b'Editor failed')
  assert open(path,'rb').read()==before
  os.write(master,b'\x1b');time.sleep(.1)
 elif scenario=='watch':
  for action,text in [('write','external_saved'),('replace','replacement_saved'),('remove','missing'),('restore','restored')]:
   started=time.monotonic()
   if action=='remove':os.unlink(path)
   elif action=='replace':
    open(path+'.tmp','w').write("name = '"+text+"'\n");os.replace(path+'.tmp',path)
   else:open(path,'w').write("name = '"+text+"'\n")
   wait_for(text.encode(),1.95)
   print(action,round(time.monotonic()-started,3),'seconds')
 if scenario not in ('editor','watch'):assert open(path,'rb').read()==original
 if scenario=='watch':
  os.chmod(path,0);wait_for(b'inaccessible',1.95)
  os.chmod(path,0o600);wait_for(b'restored',1.95)
 os.write(master,b'q')
 deadline=time.monotonic()+5
 while time.monotonic()<deadline:
  p,status=os.waitpid(pid,os.WNOHANG)
  if p:
   assert os.waitstatus_to_exitcode(status)==0,status
   print(scenario+' passed');break
  time.sleep(.02)
 else:raise AssertionError('normal exit timed out')
finally:
 try:os.kill(pid,signal.SIGKILL)
 except ProcessLookupError:pass
 os.close(master)
