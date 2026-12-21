import org.gradle.api.tasks.Exec

plugins {
    id("com.android.application")
}

// The version this build says it is: the tag it was built from (make
// passes it), or dev.
val samewayVersion: String = (project.findProperty("samewayVersion") as String?) ?: "dev"

android {
    namespace = "app.sameway"
    compileSdk = 35

    defaultConfig {
        applicationId = "app.sameway"
        minSdk = 26
        targetSdk = 35
        versionCode = ((project.findProperty("samewayVersionCode") as String?) ?: "1").toInt()
        versionName = samewayVersion
        ndk {
            // The phones and tablets sold (arm64) and the emulator on a PC (x86_64).
            abiFilters += listOf("arm64-v8a", "x86_64")
        }
    }

    buildTypes {
        release {
            isMinifyEnabled = false
        }
    }

    compileOptions {
        sourceCompatibility = JavaVersion.VERSION_17
        targetCompatibility = JavaVersion.VERSION_17
    }

    // The engine is a program, not a library: it is packed as
    // libsameway.so so Android unpacks it beside the app, the one place an
    // app may run a program from, and it is left as Go built it.
    packaging {
        jniLibs {
            useLegacyPackaging = true
            keepDebugSymbols += "**/libsameway.so"
        }
    }

    sourceSets["main"].jniLibs.srcDir(layout.buildDirectory.dir("engine"))
}

// Sameway itself, built by Go for each kind of processor, without
// Tailscale (the phone's own Tailscale app does that) and without cgo,
// so no Android NDK is needed.
val abis = mapOf("arm64-v8a" to "arm64", "x86_64" to "amd64")
val buildEngine = tasks.register("buildEngine")
abis.forEach { (abi, goarch) ->
    val one = tasks.register<Exec>("buildEngine_$goarch") {
        val out = layout.buildDirectory.file("engine/$abi/libsameway.so")
        workingDir = rootProject.projectDir.parentFile
        environment("CGO_ENABLED", "0")
        environment("GOOS", "android")
        environment("GOARCH", goarch)
        commandLine(
            "go", "build", "-trimpath", "-tags", "notailscale",
            "-ldflags", "-s -w -X github.com/tristanlawrenceguy/sameway/internal/update.Version=$samewayVersion",
            "-o", out.get().asFile.absolutePath, "./cmd/sameway",
        )
        inputs.dir(rootProject.projectDir.parentFile.resolve("cmd"))
        inputs.dir(rootProject.projectDir.parentFile.resolve("internal"))
        inputs.dir(rootProject.projectDir.parentFile.resolve("design"))
        inputs.dir(rootProject.projectDir.parentFile.resolve("examples/workspaces/starter"))
        inputs.file(rootProject.projectDir.parentFile.resolve("go.mod"))
        outputs.file(out)
    }
    buildEngine.configure { dependsOn(one) }
}
tasks.named("preBuild") { dependsOn(buildEngine) }
