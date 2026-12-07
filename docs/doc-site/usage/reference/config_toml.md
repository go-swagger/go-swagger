```toml
acceptdefinitionsonly = false
allowenumci = false
apipackage = ''
cliappname = ''
clientpackage = ''
clipackage = ''
compatibilitymode = ''
copyright = ''
defaultconsumes = 'application/json'
defaultproduces = 'application/json'
defaultscheme = 'http'
dumpdata = false
ensuretarget = false
excludespec = false
existingmodels = ''
flagstrategy = ''
ignoreoperations = false
implementationpackage = ''
includecli = false
includehandler = false
includemain = false
includemodel = false
includeparameters = false
includeresponses = false
includesupport = false
includeurlbuilder = false
includevalidator = true
isclient = false
ismarkdown = false
legacynaming = false
mainpackage = ''
markdownoutput = ''
modelpackage = ''
name = ''
nodefaultomitempty = false
principal = 'any'
principalcustomiface = false
propertiesspecorder = false
regenerateconfigureapi = false
restricted = false
returnerrors = false
rooted = ''
serverpackage = ''
skiptagpackages = false
spec = ''
strictadditionalproperties = false
strictresponders = false
target = '.'
template = ''
templatedir = ''
templateplugin = ''
validatespec = false
wantsgetters = false
wantsrootederrorpath = false
wantsstringer = false
withgorungogenerate = false
withsprig = false
withxml = false

[flattenopts]
basepath = ''
continueonerror = false
expand = false
keepnames = false
minimal = true
removeunused = false
verbose = true

[formatting]
[formatting.gofumpt]
enabled = false
langversion = ''

[languageopts]
reservedwords = ['break', 'default', 'func', 'interface', 'select', 'case', 'defer', 'go', 'map', 'struct', 'chan', 'else', 'goto', 'package', 'switch', 'const', 'fallthrough', 'if', 'range', 'type', 'continue', 'for', 'import', 'return', 'var']

[sections]
operations = []

[[sections.application]]
filename = ''
name = 'server'
skipexists = false
skipformat = false
source = 'serverServer'
target = ''

[[sections.application]]
filename = ''
name = 'builder'
skipexists = false
skipformat = false
source = 'serverBuilder'
target = ''

[[sections.application]]
filename = ''
name = 'doc'
skipexists = false
skipformat = false
source = 'serverDoc'
target = ''

[[sections.application]]
filename = ''
name = 'embedded_spec'
skipexists = false
skipformat = false
source = 'swaggerJsonEmbed'
target = ''

[[sections.application]]
filename = ''
name = 'configure'
skipexists = true
skipformat = false
source = 'serverConfigureapi'
target = ''
```
