using System;
using System.Collections.Generic;
using System.IO;
using System.IO.Pipes;
using System.Linq;
using System.Text;
using System.Text.RegularExpressions;
using dnlib.DotNet;
using dnlib.DotNet.Emit;
using dnlib.DotNet.Writer;

namespace EternalTreePatcher;

internal static class Program
{
    private const string OutDir = @"out";

    private static string FindDecryptedDir()
    {
        var cwdPath = Path.GetFullPath(@"..\decrypted_dlls");
        if (Directory.Exists(cwdPath)) return cwdPath;

        var dir = AppContext.BaseDirectory;
        for (int i = 0; i < 6; i++)
        {
            var candidate = Path.Combine(dir, "decrypted_dlls");
            if (Directory.Exists(candidate)) return candidate;
            var parent = Path.GetDirectoryName(dir);
            if (parent == null) break;
            dir = parent;
        }

        throw new DirectoryNotFoundException(
            $"decrypted_dlls not found from {AppContext.BaseDirectory} or {Environment.CurrentDirectory}");
    }

    private static readonly Regex RouteRe =
        new(@"^[a-z][a-zA-Z0-9]*\.[a-zA-Z][a-zA-Z0-9]*Handler\.[a-zA-Z][a-zA-Z0-9]*$",
            RegexOptions.Compiled);

    private static void Main(string[] args)
    {
        if (args.Length == 0)
        {
            PrintUsage();
            return;
        }

        var cmd = args[0];
        switch (cmd)
        {
            case "routes":
                ExtractRoutes();
                break;
            case "patch":
                PatchAll();
                break;
            case "logger":
                RunLogger();
                break;
            case "patch-one":
                if (args.Length < 3)
                {
                    Console.WriteLine("usage: patch-one <dll> <output>");
                    return;
                }
                PatchOne(args[1], args[2]);
                break;
            case "list":
                ListTypes();
                break;
            case "find":
                if (args.Length < 2)
                {
                    Console.WriteLine("usage: find <TypeName>");
                    return;
                }
                FindType(args[1]);
                break;
            default:
                PrintUsage();
                break;
        }
    }

    private static void PrintUsage()
    {
        Console.WriteLine("usage:");
        Console.WriteLine("  patcher routes           extract Pomelo routes from all DLLs");
        Console.WriteLine("  patcher patch            patch SteamManager + Initializer");
        Console.WriteLine("  patcher patch-one <in> <out>   patch single DLL (SteamManager+Initializer)");
        Console.WriteLine("  patcher logger           start named pipe log server (colored client logs)");
        Console.WriteLine("  patcher list             list all types in all DLLs (for exploration)");
    }

    private static IEnumerable<string> EnumerateDlls()
    {
        var dir = FindDecryptedDir();
        return Directory.EnumerateFiles(dir, "*.dll").OrderBy(f => f);
    }

    private static IEnumerable<string> EnumerateDecryptedDlls()
    {
        var dir = FindDecryptedDir();
        return Directory.EnumerateFiles(dir, "*_decrypted.dll").OrderBy(f => f);
    }

    private static void ExtractRoutes()
    {
        var routes = new SortedSet<string>();
        var pushEvents = new SortedSet<string>();
        var pushRe = new Regex(@"^[a-z][a-zA-Z0-9]{4,38}$", RegexOptions.Compiled);

        foreach (var path in EnumerateDlls())
        {
            try
            {
                var mod = ModuleDefMD.Load(path);
                foreach (var str in EnumUserStrings(mod))
                {
                    if (RouteRe.IsMatch(str))
                        routes.Add(str);
                    else if (pushRe.IsMatch(str) && IsLikelyPushEvent(str))
                        pushEvents.Add(str);
                }
            }
            catch (Exception ex)
            {
                Console.WriteLine($"! {Path.GetFileName(path)}: {ex.Message}");
            }
        }

        var sb = new StringBuilder();
        sb.AppendLine("=== Pomelo Handler Routes ===");
        var grouped = routes.GroupBy(r => r.Split('.')[0]).OrderBy(g => g.Key);
        foreach (var g in grouped)
        {
            sb.AppendLine($"\n[{g.Key}] ({g.Count()})");
            foreach (var r in g.OrderBy(x => x))
                sb.AppendLine($"  {r}");
        }

        sb.AppendLine("\n=== Push Event Candidates ===");
        foreach (var p in pushEvents)
            sb.AppendLine($"  {p}");

        var outPath = Path.GetFullPath(Path.Combine(OutDir, "routes.txt"));
        Directory.CreateDirectory(Path.GetDirectoryName(outPath)!);
        File.WriteAllText(outPath, sb.ToString());

        Console.WriteLine($"Handler routes: {routes.Count}");
        Console.WriteLine($"Push candidates: {pushEvents.Count}");
        Console.WriteLine($"Output: {outPath}");
    }

    private static IEnumerable<string> EnumUserStrings(ModuleDefMD mod)
    {
        foreach (var t in mod.GetTypes())
        {
            foreach (var m in t.Methods)
            {
                if (!m.HasBody) continue;
                foreach (var ins in m.Body.Instructions)
                {
                    if (ins.OpCode == OpCodes.Ldstr && ins.Operand is string s)
                        yield return s;
                }
            }
        }
    }

    private static bool IsLikelyPushEvent(string s)
    {
        if (s.Length < 5 || s.Length > 40) return false;
        if (s.StartsWith("get", StringComparison.Ordinal)) return false;
        if (s.Contains(' ') || s.Contains('_')) return false;
        // Heuristic: camelCase starting with a verb-like prefix
        var prefixes = new[]
        {
            "update","notify","change","refresh","sync","on","user","raid","boss","guild","new","add","remove","del","set"
        };
        return prefixes.Any(p => s.StartsWith(p, StringComparison.OrdinalIgnoreCase));
    }

    private static void ListTypes()
    {
        foreach (var path in EnumerateDlls())
        {
            try
            {
                var mod = ModuleDefMD.Load(path);
                Console.WriteLine($"\n=== {Path.GetFileName(path)} ===");
                foreach (var t in mod.GetTypes().Take(50))
                    Console.WriteLine($"  {t.FullName}");
            }
            catch (Exception ex)
            {
                Console.WriteLine($"! {Path.GetFileName(path)}: {ex.Message}");
            }
        }
    }

    private static void FindType(string name)
    {
        foreach (var path in EnumerateDlls())
        {
            try
            {
                var mod = ModuleDefMD.Load(path);
                foreach (var t in mod.GetTypes())
                {
                    if (t.Name == name || t.FullName == name)
                    {
                        Console.WriteLine($"{Path.GetFileName(path)}: {t.FullName}");
                    }
                }
            }
            catch (Exception ex)
            {
                Console.WriteLine($"! {Path.GetFileName(path)}: {ex.Message}");
            }
        }
    }

    private const string PipeName = "yjzs-log";

    private static void RunLogger()
    {
        Console.Title = "YJZS Client Logger";
        Directory.CreateDirectory("logs");
        Console.WriteLine($"[logger] waiting for client on \\\\.\\pipe\\{PipeName} ...");

        while (true)
        {
            NamedPipeServerStream pipe;
            try
            {
                pipe = new NamedPipeServerStream(PipeName, PipeDirection.In, 4,
                    PipeTransmissionMode.Byte, PipeOptions.Asynchronous);
            }
            catch (Exception ex)
            {
                Console.WriteLine($"[error] cannot create pipe: {ex.Message}");
                return;
            }

            try
            {
                pipe.WaitForConnection();
            }
            catch (Exception ex)
            {
                Console.WriteLine($"[error] pipe wait failed: {ex.Message}");
                pipe.Dispose();
                return;
            }

            Console.WriteLine("[logger] client connected");

            using (pipe)
            using (var reader = new StreamReader(pipe, Encoding.UTF8))
            {
                string line;
                while ((line = reader.ReadLine()) != null)
                {
                    ProcessLogLine(line);
                }
            }

            Console.WriteLine("[logger] client disconnected, waiting for new connection ...");
        }
    }

    private static void ProcessLogLine(string line)
    {
        var idx = line.IndexOf('\t');
        string level, message;
        if (idx > 0)
        {
            level = line.Substring(0, idx);
            message = line.Substring(idx + 1);
        }
        else
        {
            level = "Log";
            message = line;
        }

        ConsoleColor color;
        string tag;
        switch (level)
        {
            case "Error":
            case "Exception":
            case "Assert":
                color = ConsoleColor.Red;
                tag = level.ToUpper();
                break;
            case "Warning":
                color = ConsoleColor.Yellow;
                tag = "WARN";
                break;
            default:
                color = ConsoleColor.Gray;
                tag = "LOG";
                break;
        }

        var time = DateTime.Now.ToString("HH:mm:ss");
        var output = $"[{time}] [{tag}] {message}";

        var prev = Console.ForegroundColor;
        Console.ForegroundColor = color;
        Console.WriteLine(output);
        Console.ForegroundColor = prev;

        try
        {
            var logFile = Path.Combine("logs", $"client_{DateTime.Now:yyyyMMdd}.log");
            File.AppendAllText(logFile, output + Environment.NewLine);
        }
        catch
        {
            // best-effort file logging
        }
    }

    private static void PatchAll()
    {
        Directory.CreateDirectory(Path.GetFullPath(OutDir));
        foreach (var path in EnumerateDecryptedDlls())
        {
            var name = Path.GetFileName(path);
            var outPath = Path.Combine(Path.GetFullPath(OutDir), name);
            try
            {
                if (PatchOne(path, outPath))
                    Console.WriteLine($"[patched] {name}");
            }
            catch (Exception ex)
            {
                Console.WriteLine($"! {name}: {ex.Message}");
            }
        }
    }

    private static bool PatchOne(string inPath, string outPath)
    {
        var mod = ModuleDefMD.Load(inPath);
        var changed = false;

        // Patch 1: SteamManager.Awake() — stub SteamAPI calls
        var steamMgr = mod.Find("SteamManager", false);
        if (steamMgr != null)
        {
            var awake = steamMgr.FindMethod("Awake");
            if (awake != null && awake.HasBody)
            {
                PatchSteamManagerAwake(awake);
                changed = true;
            }
            var onEnable = steamMgr.FindMethod("OnEnable");
            if (onEnable != null && onEnable.HasBody)
            {
                PatchSteamManagerOnEnable(onEnable);
                changed = true;
            }
            var onDestroy = steamMgr.FindMethod("OnDestroy");
            if (onDestroy != null && onDestroy.HasBody)
            {
                PatchSteamManagerOnDestroy(onDestroy);
                changed = true;
            }
            var update = steamMgr.FindMethod("Update");
            if (update != null && update.HasBody)
            {
                PatchSteamManagerUpdate(update);
                changed = true;
            }
            var start = steamMgr.FindMethod("Start");
            if (start != null && start.HasBody)
            {
                PatchSteamManagerStart(start);
                changed = true;
            }
        }

        // Patch 2: Initializer.Initialize() — remove BugReporter.Initialize call
        var init = mod.Find("Initializer", false);
        if (init != null)
        {
            var method = init.FindMethod("Initialize");
            if (method != null && method.HasBody)
            {
                PatchInitializer(method);
                changed = true;
            }
        }

        // Patch 3: AntiCheat — stub Update + NormalHandler (prevents timeScale tampering)
        var antiCheat = mod.Find("AntiCheat", false);
        if (antiCheat != null)
        {
            foreach (var m in antiCheat.Methods)
            {
                if (!m.HasBody) continue;
                if (m.Name == "Update" || m.Name == "NormalHandler")
                {
                    StubVoidMethod(m);
                    Console.WriteLine($"  [patch] AntiCheat.{m.Name}() stubbed");
                    changed = true;
                }
            }
        }

        // Patch 4: ThinkingAnalyticsUtility — stub all static Track* methods (no telemetry)
        var ta = mod.Find("ThinkingAnalyticsUtility", false);
        if (ta != null)
        {
            foreach (var m in ta.Methods)
            {
                if (!m.HasBody) continue;
                if (m.IsStatic && m.ReturnType?.FullName == "System.Void"
                    && m.Name != ".cctor")
                {
                    StubVoidMethod(m);
                    Console.WriteLine($"  [patch] ThinkingAnalyticsUtility.{m.Name}() stubbed");
                    changed = true;
                }
            }
        }

        // Patch 5: VersionChecker.Check — skip hot update check, directly invoke callback
        var versionChecker = mod.Find("VersionChecker", false);
        if (versionChecker != null)
        {
            var checkMethod = versionChecker.FindMethod("Check");
            if (checkMethod != null && checkMethod.HasBody)
            {
                PatchVersionChecker(checkMethod);
                changed = true;
            }
        }

        // Patch 6: WhiteListChecker.CheckMaintainStatus — skip whitelist HTTP checks
        var whiteList = mod.Find("WhiteListChecker", false);
        if (whiteList != null)
        {
            var checkMaintain = whiteList.FindMethod("CheckMaintainStatus");
            if (checkMaintain != null && checkMaintain.HasBody)
            {
                StubVoidMethod(checkMaintain);
                Console.WriteLine($"  [patch] WhiteListChecker.CheckMaintainStatus() stubbed");
                changed = true;
            }
        }

        // Patch 7: SteamManagerExtension.GetSteamBaseData — multi-account uid from PlayerSettings
        var steamExt = mod.Find("SteamManagerExtension", false);
        if (steamExt != null)
        {
            var getSteamBaseData = steamExt.FindMethod("GetSteamBaseData");
            if (getSteamBaseData != null && getSteamBaseData.HasBody)
            {
                PatchGetSteamBaseData(mod, getSteamBaseData);
                changed = true;
            }
        }

        // Patch 8: LogHook — inject console log capture into Initializer
        if (mod.Find("Initializer", false) != null)
        {
            try
            {
                PatchLogHook(mod);
                changed = true;
            }
            catch (InvalidOperationException ex)
            {
                Console.WriteLine($"  [skip] LogHook: {ex.Message}");
            }
        }

        if (!changed)
        {
            Console.WriteLine($"  (no patches applicable) {Path.GetFileName(inPath)}");
            return false;
        }

        var opts = new ModuleWriterOptions(mod);
        opts.WritePdb = false;
        opts.MetadataOptions.Flags |= MetadataFlags.KeepOldMaxStack;
        mod.Write(outPath, opts);
        return true;
    }

    private static void PatchSteamManagerAwake(MethodDef method)
    {
        var body = method.Body;
        var instr = body.Instructions;

        // Build a minimal body: set s_instance = this; s_EverInitialized = true; m_bInitialized = true; return;
        var ctx = method.DeclaringType;
        var sInstance = ctx.FindField("s_instance");
        var sEver = ctx.FindField("s_EverInitialized");
        var mInit = ctx.FindField("m_bInitialized");

        instr.Clear();
        body.ExceptionHandlers.Clear();
        if (sInstance != null)
        {
            instr.Add(OpCodes.Ldarg_0.ToInstruction());
            instr.Add(OpCodes.Stsfld.ToInstruction(sInstance));
        }
        if (mInit != null)
        {
            instr.Add(OpCodes.Ldarg_0.ToInstruction());
            instr.Add(OpCodes.Ldc_I4_1.ToInstruction());
            instr.Add(OpCodes.Stfld.ToInstruction(mInit));
        }
        if (sEver != null)
        {
            instr.Add(OpCodes.Ldc_I4_1.ToInstruction());
            instr.Add(OpCodes.Stsfld.ToInstruction(sEver));
        }
        instr.Add(OpCodes.Ret.ToInstruction());

        body.MaxStack = 2;
        body.UpdateInstructionOffsets();
        Console.WriteLine($"  [patch] SteamManager.Awake() stubbed");
    }

    private static void PatchSteamManagerOnEnable(MethodDef method)
    {
        StubVoidMethod(method);
        Console.WriteLine($"  [patch] SteamManager.OnEnable() stubbed");
    }

    private static void PatchSteamManagerOnDestroy(MethodDef method)
    {
        var ctx = method.DeclaringType;
        var sInstance = ctx.FindField("s_instance");
        var b = method.Body;
        b.Instructions.Clear();
        b.ExceptionHandlers.Clear();
        if (sInstance != null)
        {
            b.Instructions.Add(OpCodes.Ldnull.ToInstruction());
            b.Instructions.Add(OpCodes.Stsfld.ToInstruction(sInstance));
        }
        b.Instructions.Add(OpCodes.Ret.ToInstruction());
        b.MaxStack = 1;
        b.UpdateInstructionOffsets();
        Console.WriteLine($"  [patch] SteamManager.OnDestroy() stubbed");
    }

    private static void PatchSteamManagerUpdate(MethodDef method)
    {
        StubVoidMethod(method);
        Console.WriteLine($"  [patch] SteamManager.Update() stubbed");
    }

    private static void PatchSteamManagerStart(MethodDef method)
    {
        StubVoidMethod(method);
        Console.WriteLine($"  [patch] SteamManager.Start() stubbed");
    }

    private static void StubVoidMethod(MethodDef method)
    {
        var b = method.Body;
        b.Instructions.Clear();
        b.ExceptionHandlers.Clear();
        b.Instructions.Add(OpCodes.Ret.ToInstruction());
        b.MaxStack = 0;
        b.UpdateInstructionOffsets();
        b.Variables.Clear();
    }

    private static void PatchVersionChecker(MethodDef method)
    {
        IMethod execEx = null;
        foreach (var ins in method.Body.Instructions)
        {
            if (ins.OpCode == OpCodes.Call && ins.Operand is IMethod m)
            {
                if (m.Name == "Ex" && m.DeclaringType?.Name == "Exec")
                {
                    execEx = m;
                    break;
                }
            }
        }

        var body = method.Body;
        var instr = body.Instructions;
        instr.Clear();
        body.ExceptionHandlers.Clear();
        body.Variables.Clear();

        if (execEx == null)
            throw new InvalidOperationException("Exec.Ex method reference not found in VersionChecker.Check");

        instr.Add(OpCodes.Ldarg_0.ToInstruction());
        instr.Add(OpCodes.Call.ToInstruction(execEx));
        instr.Add(OpCodes.Pop.ToInstruction());
        instr.Add(OpCodes.Ret.ToInstruction());
        body.MaxStack = 1;
        body.UpdateInstructionOffsets();
        Console.WriteLine($"  [patch] VersionChecker.Check() stubbed (skip hot update)");
    }

    private static void PatchInitializer(MethodDef method)
    {
        // NOP-out every BugReporter.Initialize(...) call and the instructions that
        // pushed its arguments. We walk backwards from the call until the operand
        // stack depth returns to what it was before the call's argument setup.
        var body = method.Body;
        var instr = body.Instructions;
        var toNop = new HashSet<int>();

        for (int i = 0; i < instr.Count; i++)
        {
            if (instr[i].OpCode != OpCodes.Call) continue;
            if (instr[i].Operand is not IMethod m) continue;
            if (m.Name != "Initialize" || m.DeclaringType?.Name != "BugReporter") continue;

            int stackDepth = 0;
            int j = i - 1;
            while (j >= 0 && stackDepth < 2)
            {
                stackDepth -= StackPop(instr[j]);
                stackDepth += StackPush(instr[j]);
                j--;
            }
            for (int k = j + 1; k <= i; k++)
                toNop.Add(k);
        }

        foreach (var idx in toNop)
            instr[idx] = OpCodes.Nop.ToInstruction();

        body.UpdateInstructionOffsets();
        Console.WriteLine($"  [patch] Initializer.Initialize() BugReporter call NOP-ed");
    }

    private static int StackPush(Instruction ins)
    {
        var op = ins.OpCode;
        if (op == OpCodes.Ldstr || op == OpCodes.Ldloc || op == OpCodes.Ldloc_0
            || op == OpCodes.Ldloc_1 || op == OpCodes.Ldloc_2 || op == OpCodes.Ldloc_3
            || op == OpCodes.Ldarg || op == OpCodes.Ldarg_0 || op == OpCodes.Ldarg_1
            || op == OpCodes.Ldarg_2 || op == OpCodes.Ldarg_3 || op == OpCodes.Ldc_I4
            || op == OpCodes.Ldc_I4_0 || op == OpCodes.Ldc_I4_1 || op == OpCodes.Ldc_I8
            || op == OpCodes.Ldc_R8 || op == OpCodes.Ldnull || op == OpCodes.Ldfld
            || op == OpCodes.Ldsfld)
            return 1;
        if (op == OpCodes.Call || op == OpCodes.Callvirt)
        {
            if (ins.Operand is MethodDef m)
            {
                int pops = m.Parameters.Count + (m.HasThis ? 1 : 0);
                int push = m.ReturnType?.FullName == "System.Void" ? 0 : 1;
                return push - pops;
            }
            return -1;
        }
        return op.StackBehaviourPush == dnlib.DotNet.Emit.StackBehaviour.Push0 ? 0 : 1;
    }

    private static int StackPop(Instruction ins)
    {
        var op = ins.OpCode;
        if (op == OpCodes.Call || op == OpCodes.Callvirt)
        {
            if (ins.Operand is MethodDef m)
                return m.Parameters.Count + (m.HasThis ? 1 : 0);
            return 0;
        }
        if (op == OpCodes.Stloc || op == OpCodes.Stloc_0 || op == OpCodes.Stloc_1
            || op == OpCodes.Stloc_2 || op == OpCodes.Stloc_3 || op == OpCodes.Starg
            || op == OpCodes.Stfld || op == OpCodes.Stsfld || op == OpCodes.Pop)
            return 1;
        return op.StackBehaviourPop == dnlib.DotNet.Emit.StackBehaviour.Pop0 ? 0 : 1;
    }

    private static void PatchGetSteamBaseData(ModuleDef mod, MethodDef method)
    {
        var body = method.Body;
        var instr = body.Instructions;

        // 1. Find ValueTuple ctor from original body
        IMethod valueTupleCtor = null;
        foreach (var ins in instr)
        {
            if (ins.OpCode == OpCodes.Newobj && ins.Operand is IMethod m)
            {
                if (m.DeclaringType.FullName.Contains("ValueTuple"))
                {
                    valueTupleCtor = m;
                    break;
                }
            }
        }
        if (valueTupleCtor == null)
            throw new InvalidOperationException("ValueTuple constructor not found in GetSteamBaseData");

        // 2. Find CSteamID type ref from original body (initobj or field refs)
        ITypeDefOrRef csteamIdRef = null;
        foreach (var ins in instr)
        {
            if (ins.OpCode == OpCodes.Initobj && ins.Operand is ITypeDefOrRef t)
            {
                if (t.FullName == "Steamworks.CSteamID")
                {
                    csteamIdRef = t;
                    break;
                }
            }
        }
        if (csteamIdRef == null)
        {
            // Fallback: scan type refs in module
            foreach (var tr in mod.GetTypeRefs())
            {
                if (tr.FullName == "Steamworks.CSteamID")
                {
                    csteamIdRef = tr;
                    break;
                }
            }
        }
        if (csteamIdRef == null)
            throw new InvalidOperationException("Steamworks.CSteamID type ref not found");

        // 3. Create m_SteamID field reference (ulong field on CSteamID)
        var mSteamIdField = new MemberRefUser(mod, "m_SteamID",
            new FieldSig(mod.CorLibTypes.UInt64), csteamIdRef);

        // 4. Find PlayerSettings.GetString / SetString (defined in this module)
        var playerSettings = mod.Find("Framework.PlayerSettings", false)
            ?? throw new InvalidOperationException("Framework.PlayerSettings not found in module");

        MethodDef getStringMethod = null, setStringMethod = null;
        foreach (var m in playerSettings.Methods)
        {
            if (m.Name == "GetString" && m.Parameters.Count == 3) getStringMethod = m;
            if (m.Name == "SetString" && m.Parameters.Count == 3) setStringMethod = m;
        }
        if (getStringMethod == null)
            throw new InvalidOperationException("PlayerSettings.GetString(string,string,bool) not found");
        if (setStringMethod == null)
            throw new InvalidOperationException("PlayerSettings.SetString(string,string,bool) not found");

        // 5. Import mscorlib method references
        var isNullOrEmpty = mod.Import(
            typeof(string).GetMethod("IsNullOrEmpty", new[] { typeof(string) })
            ?? throw new InvalidOperationException("String.IsNullOrEmpty not found"));
        var newGuid = mod.Import(
            typeof(System.Guid).GetMethod("NewGuid", Type.EmptyTypes)
            ?? throw new InvalidOperationException("Guid.NewGuid not found"));
        var guidGetHashCode = mod.Import(
            typeof(System.Guid).GetMethod("GetHashCode", Type.EmptyTypes)
            ?? throw new InvalidOperationException("Guid.GetHashCode not found"));
        var int32ToString = mod.Import(
            typeof(int).GetMethod("ToString", Type.EmptyTypes)
            ?? throw new InvalidOperationException("Int32.ToString not found"));
        var uint64TryParse = mod.Import(
            typeof(ulong).GetMethod("TryParse", new[] { typeof(string), typeof(ulong).MakeByRefType() })
            ?? throw new InvalidOperationException("UInt64.TryParse not found"));

        // 6. Build new method body
        instr.Clear();
        body.ExceptionHandlers.Clear();
        body.Variables.Clear();

        var uidStrLocal = new Local(mod.CorLibTypes.String);
        var randIntLocal = new Local(mod.CorLibTypes.Int32);
        var parsedUidLocal = new Local(mod.CorLibTypes.UInt64);
        var csidLocal = new Local(new ValueTypeSig(csteamIdRef));
        body.Variables.Add(uidStrLocal);       // [0]
        body.Variables.Add(randIntLocal);      // [1]
        body.Variables.Add(parsedUidLocal);    // [2]
        body.Variables.Add(csidLocal);         // [3]

        // uidStr = PlayerSettings.GetString("login.uid", "", false)
        instr.Add(OpCodes.Ldstr.ToInstruction("login.uid"));
        instr.Add(OpCodes.Ldstr.ToInstruction(""));
        instr.Add(OpCodes.Ldc_I4_0.ToInstruction());
        instr.Add(OpCodes.Call.ToInstruction(getStringMethod));
        instr.Add(OpCodes.Stloc_0.ToInstruction());

        // if (!string.IsNullOrEmpty(uidStr)) goto L_HAVE
        instr.Add(OpCodes.Ldloc_0.ToInstruction());
        instr.Add(OpCodes.Call.ToInstruction(isNullOrEmpty));
        var lHave = OpCodes.Nop.ToInstruction();
        instr.Add(OpCodes.Brfalse.ToInstruction(lHave));

        // randInt = Guid.NewGuid().GetHashCode() & 0x7FFFFFFF
        instr.Add(OpCodes.Call.ToInstruction(newGuid));
        instr.Add(OpCodes.Call.ToInstruction(guidGetHashCode));
        instr.Add(OpCodes.Ldc_I4.ToInstruction(0x7FFFFFFF));
        instr.Add(OpCodes.And.ToInstruction());
        instr.Add(OpCodes.Stloc_1.ToInstruction());

        // uidStr = randInt.ToString()
        instr.Add(OpCodes.Ldloca_S.ToInstruction(randIntLocal));
        instr.Add(OpCodes.Call.ToInstruction(int32ToString));
        instr.Add(OpCodes.Stloc_0.ToInstruction());

        // PlayerSettings.SetString("login.uid", uidStr, false)
        instr.Add(OpCodes.Ldstr.ToInstruction("login.uid"));
        instr.Add(OpCodes.Ldloc_0.ToInstruction());
        instr.Add(OpCodes.Ldc_I4_0.ToInstruction());
        instr.Add(OpCodes.Call.ToInstruction(setStringMethod));

        // L_HAVE:
        instr.Add(lHave);

        // ulong.TryParse(uidStr, out parsedUid)
        instr.Add(OpCodes.Ldloc_0.ToInstruction());
        instr.Add(OpCodes.Ldloca_S.ToInstruction(parsedUidLocal));
        instr.Add(OpCodes.Call.ToInstruction(uint64TryParse));
        instr.Add(OpCodes.Pop.ToInstruction());

        // csid = default(CSteamID)
        instr.Add(OpCodes.Ldloca_S.ToInstruction(csidLocal));
        instr.Add(OpCodes.Initobj.ToInstruction(csteamIdRef));

        // csid.m_SteamID = parsedUid
        instr.Add(OpCodes.Ldloc_3.ToInstruction());
        instr.Add(OpCodes.Ldloc_2.ToInstruction());
        instr.Add(OpCodes.Stfld.ToInstruction(mSteamIdField));

        // return (csid, "", "", "", false)
        instr.Add(OpCodes.Ldloc_3.ToInstruction());
        instr.Add(OpCodes.Ldstr.ToInstruction(""));
        instr.Add(OpCodes.Ldstr.ToInstruction(""));
        instr.Add(OpCodes.Ldstr.ToInstruction(""));
        instr.Add(OpCodes.Ldc_I4_0.ToInstruction());
        instr.Add(OpCodes.Newobj.ToInstruction(valueTupleCtor));
        instr.Add(OpCodes.Ret.ToInstruction());

        body.MaxStack = 5;
        body.UpdateInstructionOffsets();
        Console.WriteLine($"  [patch] SteamManagerExtension.GetSteamBaseData() rewritten (multi-account uid)");
    }

    private static void PatchLogHook(ModuleDef mod)
    {
        // Find UnityEngine type refs
        TypeRef applicationRef = null;
        TypeRef logTypeRef = null;
        TypeRef logCallbackRef = null;
        foreach (var tr in mod.GetTypeRefs())
        {
            if (tr.FullName == "UnityEngine.Application") applicationRef = tr;
            else if (tr.FullName == "UnityEngine.LogType") logTypeRef = tr;
            else if (tr.FullName == "UnityEngine.Application/LogCallback") logCallbackRef = tr;
        }
        if (applicationRef == null)
            throw new InvalidOperationException("UnityEngine.Application type ref not found");

        if (logTypeRef == null)
        {
            logTypeRef = new TypeRefUser(mod, "UnityEngine", "LogType",
                (IResolutionScope)applicationRef.DefinitionAssembly);
        }

        if (mod.Find("EternalTreePS.LogHook", false) != null)
        {
            Console.WriteLine("  [skip] LogHook already exists");
            return;
        }

        // mscorlib type refs
        var corlib = mod.CorLibTypes.AssemblyRef;
        var streamWriterRef = new TypeRefUser(mod, "System.IO", "StreamWriter", corlib);
        var streamRef = new TypeRefUser(mod, "System.IO", "Stream", corlib);
        var fileStreamRef = new TypeRefUser(mod, "System.IO", "FileStream", corlib);
        var fileModeRef = new TypeRefUser(mod, "System.IO", "FileMode", corlib);
        var fileAccessRef = new TypeRefUser(mod, "System.IO", "FileAccess", corlib);
        var stringRef = new TypeRefUser(mod, "System", "String", corlib);
        var exceptionRef = new TypeRefUser(mod, "System", "Exception", corlib);

        // Create EternalTreePS.LogHook type
        var logHookType = new TypeDefUser("EternalTreePS", "LogHook",
            mod.CorLibTypes.Object.TypeDefOrRef);
        logHookType.Attributes = TypeAttributes.Public | TypeAttributes.Abstract |
                                 TypeAttributes.Sealed | TypeAttributes.BeforeFieldInit;
        mod.Types.Add(logHookType);

        // Type signatures
        var stringSig = mod.CorLibTypes.String;
        var logTypeSig = new ValueTypeSig(logTypeRef);
        var streamSig = new ClassSig(streamRef);
        var fileModeSig = new ValueTypeSig(fileModeRef);
        var fileAccessSig = new ValueTypeSig(fileAccessRef);
        var streamWriterSig = new ClassSig(streamWriterRef);

        // Static field: pipeWriter (StreamWriter)
        var pipeWriterField = new FieldDefUser("pipeWriter",
            new FieldSig(streamWriterSig),
            FieldAttributes.Private | FieldAttributes.Static);
        logHookType.Fields.Add(pipeWriterField);

        // Determine delegate type for logMessageReceived event:
        // Modern Unity uses Action<string,string,LogType>, older uses Application.LogCallback
        TypeSig delegateSig;
        ITypeDefOrRef delegateTypeRef;
        if (logCallbackRef != null)
        {
            delegateSig = new ClassSig(logCallbackRef);
            delegateTypeRef = logCallbackRef;
        }
        else
        {
            var action3Ref = new TypeRefUser(mod, "System", "Action`3", corlib);
            delegateSig = new GenericInstSig(new ClassSig(action3Ref),
                stringSig, stringSig, logTypeSig);
            delegateTypeRef = new TypeSpecUser(delegateSig);
        }

        // Member refs
        var fileStreamCtor = new MemberRefUser(mod, ".ctor",
            MethodSig.CreateInstance(mod.CorLibTypes.Void, stringSig, fileModeSig, fileAccessSig),
            fileStreamRef);
        var streamWriterCtor = new MemberRefUser(mod, ".ctor",
            MethodSig.CreateInstance(mod.CorLibTypes.Void, streamSig), streamWriterRef);
        var setAutoFlush = new MemberRefUser(mod, "set_AutoFlush",
            MethodSig.CreateInstance(mod.CorLibTypes.Void, mod.CorLibTypes.Boolean), streamWriterRef);
        var streamWriterWrite = new MemberRefUser(mod, "Write",
            MethodSig.CreateInstance(mod.CorLibTypes.Void, stringSig), streamWriterRef);
        var stringFormat = new MemberRefUser(mod, "Format",
            MethodSig.CreateStatic(stringSig, stringSig, mod.CorLibTypes.Object, mod.CorLibTypes.Object),
            stringRef);
        var delegateCtor = new MemberRefUser(mod, ".ctor",
            MethodSig.CreateInstance(mod.CorLibTypes.Void,
                mod.CorLibTypes.Object, mod.CorLibTypes.IntPtr), delegateTypeRef);
        var addLogMessage = new MemberRefUser(mod, "add_logMessageReceived",
            MethodSig.CreateStatic(mod.CorLibTypes.Void, delegateSig), applicationRef);

        // OnLog(string condition, string stackTrace, LogType type) — write to named pipe
        var onLog = new MethodDefUser("OnLog",
            MethodSig.CreateStatic(mod.CorLibTypes.Void, stringSig, stringSig, logTypeSig));
        onLog.Attributes = MethodAttributes.Public | MethodAttributes.Static | MethodAttributes.HideBySig;
        onLog.ImplAttributes = MethodImplAttributes.IL;
        onLog.Body = new CilBody();
        logHookType.Methods.Add(onLog);

        var onLogBody = onLog.Body;
        var onLogInstr = onLogBody.Instructions;
        onLogBody.Variables.Add(new Local(stringSig));  // [0] line

        // if (pipeWriter == null) return;
        var onLogSkip = OpCodes.Nop.ToInstruction();
        onLogInstr.Add(OpCodes.Ldsfld.ToInstruction(pipeWriterField));
        onLogInstr.Add(OpCodes.Brtrue.ToInstruction(onLogSkip));
        onLogInstr.Add(OpCodes.Ret.ToInstruction());
        onLogInstr.Add(onLogSkip);

        // try { line = String.Format("{0}\t{1}\r\n", type, condition); pipeWriter.Write(line); }
        var onLogTryStart = OpCodes.Nop.ToInstruction();
        var onLogCatchStart = OpCodes.Nop.ToInstruction();
        var onLogEnd = OpCodes.Nop.ToInstruction();

        onLogInstr.Add(onLogTryStart);
        onLogInstr.Add(OpCodes.Ldstr.ToInstruction("{0}\t{1}\r\n"));
        onLogInstr.Add(OpCodes.Ldarg_2.ToInstruction());
        onLogInstr.Add(OpCodes.Box.ToInstruction(logTypeRef));
        onLogInstr.Add(OpCodes.Ldarg_0.ToInstruction());
        onLogInstr.Add(OpCodes.Call.ToInstruction(stringFormat));
        onLogInstr.Add(OpCodes.Stloc_0.ToInstruction());
        onLogInstr.Add(OpCodes.Ldsfld.ToInstruction(pipeWriterField));
        onLogInstr.Add(OpCodes.Ldloc_0.ToInstruction());
        onLogInstr.Add(OpCodes.Callvirt.ToInstruction(streamWriterWrite));
        onLogInstr.Add(OpCodes.Leave.ToInstruction(onLogEnd));

        // catch { pipeWriter = null; }
        onLogInstr.Add(onLogCatchStart);
        onLogInstr.Add(OpCodes.Pop.ToInstruction());
        onLogInstr.Add(OpCodes.Ldnull.ToInstruction());
        onLogInstr.Add(OpCodes.Stsfld.ToInstruction(pipeWriterField));
        onLogInstr.Add(OpCodes.Leave.ToInstruction(onLogEnd));

        onLogInstr.Add(onLogEnd);
        onLogInstr.Add(OpCodes.Ret.ToInstruction());

        onLogBody.ExceptionHandlers.Add(new ExceptionHandler
        {
            HandlerType = ExceptionHandlerType.Catch,
            TryStart = onLogTryStart,
            TryEnd = onLogCatchStart,
            HandlerStart = onLogCatchStart,
            HandlerEnd = onLogEnd,
            CatchType = exceptionRef
        });

        onLogBody.MaxStack = 3;
        onLogBody.UpdateInstructionOffsets();

        // Init() — open named pipe via FileStream + subscribe to logMessageReceived
        var init = new MethodDefUser("Init",
            MethodSig.CreateStatic(mod.CorLibTypes.Void));
        init.Attributes = MethodAttributes.Public | MethodAttributes.Static | MethodAttributes.HideBySig;
        init.ImplAttributes = MethodImplAttributes.IL;
        init.Body = new CilBody();
        logHookType.Methods.Add(init);

        var initBody = init.Body;
        var initInstr = initBody.Instructions;

        // try { pipeWriter = new StreamWriter(new FileStream(pipe, Open, Write)); pipeWriter.AutoFlush = true; }
        var initTryStart = OpCodes.Nop.ToInstruction();
        var initCatchStart = OpCodes.Nop.ToInstruction();
        var initAfterCatch = OpCodes.Nop.ToInstruction();

        initInstr.Add(initTryStart);
        initInstr.Add(OpCodes.Ldstr.ToInstruction(@"\\.\pipe\yjzs-log"));
        initInstr.Add(OpCodes.Ldc_I4_3.ToInstruction());   // FileMode.Open = 3
        initInstr.Add(OpCodes.Ldc_I4_2.ToInstruction());   // FileAccess.Write = 2
        initInstr.Add(OpCodes.Newobj.ToInstruction(fileStreamCtor));
        initInstr.Add(OpCodes.Newobj.ToInstruction(streamWriterCtor));
        initInstr.Add(OpCodes.Stsfld.ToInstruction(pipeWriterField));
        initInstr.Add(OpCodes.Ldsfld.ToInstruction(pipeWriterField));
        initInstr.Add(OpCodes.Ldc_I4_1.ToInstruction());
        initInstr.Add(OpCodes.Callvirt.ToInstruction(setAutoFlush));
        initInstr.Add(OpCodes.Leave.ToInstruction(initAfterCatch));

        // catch { pipeWriter = null; }
        initInstr.Add(initCatchStart);
        initInstr.Add(OpCodes.Pop.ToInstruction());
        initInstr.Add(OpCodes.Ldnull.ToInstruction());
        initInstr.Add(OpCodes.Stsfld.ToInstruction(pipeWriterField));
        initInstr.Add(OpCodes.Leave.ToInstruction(initAfterCatch));

        initInstr.Add(initAfterCatch);

        // Application.logMessageReceived += OnLog;
        initInstr.Add(OpCodes.Ldnull.ToInstruction());
        initInstr.Add(OpCodes.Ldftn.ToInstruction(onLog));
        initInstr.Add(OpCodes.Newobj.ToInstruction(delegateCtor));
        initInstr.Add(OpCodes.Call.ToInstruction(addLogMessage));
        initInstr.Add(OpCodes.Ret.ToInstruction());

        initBody.ExceptionHandlers.Add(new ExceptionHandler
        {
            HandlerType = ExceptionHandlerType.Catch,
            TryStart = initTryStart,
            TryEnd = initCatchStart,
            HandlerStart = initCatchStart,
            HandlerEnd = initAfterCatch,
            CatchType = exceptionRef
        });

        initBody.MaxStack = 3;
        initBody.UpdateInstructionOffsets();

        // Inject call to LogHook.Init() at start of Initializer.Initialize
        var initType = mod.Find("Initializer", false);
        var initMethod = initType.FindMethod("Initialize");
        if (initMethod == null || !initMethod.HasBody)
            throw new InvalidOperationException("Initializer.Initialize not found");

        initMethod.Body.Instructions.Insert(0, OpCodes.Call.ToInstruction(init));
        initMethod.Body.UpdateInstructionOffsets();

        Console.WriteLine($"  [patch] LogHook injected (named pipe client -> \\\\.\\pipe\\yjzs-log)");
    }
}
