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
            // The phones and tablets sold, and the emulator on an Apple
            // silicon Mac. Go builds for arm64 without the Android NDK;
            // for a PC's emulator (x86_64) it would need it.
            abiFilters += listOf("arm64-v8a")
        }
    }

    // A release is signed with the one key kept for it, so each version
    // installs over the last: where it is and its passwords come from the
    // environment (the release workflow sets them from the repository's
    // secrets), never from a file here. Without them a release is not
    // signed, and Android will not install it; a debug build always is.
    val keystore: String? = System.getenv("SAMEWAY_KEYSTORE")
    signingConfigs {
        if (keystore != null) {
            create("release") {
                storeFile = file(keystore)
                storePassword = System.getenv("SAMEWAY_KEYSTORE_PASSWORD")
                keyAlias = System.getenv("SAMEWAY_KEY_ALIAS")
                keyPassword = System.getenv("SAMEWAY_KEY_PASSWORD")
            }
        }
    }

    buildTypes {
        release {
            isMinifyEnabled = false
            if (keystore != null) {
                signingConfig = signingConfigs.getByName("release")
            }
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

// Sameway itself, built by Go for the phone's processor, without
// Tailscale (the phone's own Tailscale app does that) and without cgo,
// so no Android NDK is needed.
val abis = mapOf("arm64-v8a" to "arm64")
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
