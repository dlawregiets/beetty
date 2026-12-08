import java.util.Properties

plugins {
    id("com.android.application")
    // The Flutter Gradle Plugin must be applied after the Android and Kotlin Gradle plugins.
    id("dev.flutter.flutter-gradle-plugin")
}

val keystorePropertiesFile = rootProject.file("../../.toolchains/keys/keystore.properties")
val keystoreProperties = Properties().apply {
    if (keystorePropertiesFile.isFile) {
        keystorePropertiesFile.inputStream().use { load(it) }
    }
}
val personalKeystore = keystoreProperties.getProperty("storeFile")?.let {
    rootProject.file("../../$it")
}
val hasPersonalKeystore = personalKeystore?.isFile == true

// Release APKs ship arm64 only, which keeps them around 22 MB instead of
// ~63 MB. Pass -PbeettyAllAbis to package every ABI anyway.
val packageAllAbis = providers.gradleProperty("beettyAllAbis").isPresent

android {
    namespace = "com.dlawregiets.beetty"
    compileSdk = 37
    // API 37 ships only as versioned platforms (android-37.0/37.1/37.2):
    // without the minor, AGP looks for the android-37 target, which no
    // published package provides.
    compileSdkMinor = 1
    ndkVersion = flutter.ndkVersion

    compileOptions {
        isCoreLibraryDesugaringEnabled = true
        sourceCompatibility = JavaVersion.VERSION_17
        targetCompatibility = JavaVersion.VERSION_17
    }

    defaultConfig {
        // TODO: Specify your own unique Application ID (https://developer.android.com/studio/build/application-id.html).
        applicationId = "com.dlawregiets.beetty"
        // You can update the following values to match your application needs.
        // For more information, see: https://flutter.dev/to/review-gradle-config.
        minSdk = 26
        targetSdk = flutter.targetSdkVersion
        // Uses the version code from pubspec.yaml. When using split APKs, 1000 * ABI_VERSION
        // is added automatically by Flutter. (https://developer.android.com/studio/build/configure-apk-splits#configure-APK-versions)
        // You can force using the value of versionCode by specifying the `-P force-version-code-ignoring-abi=true`
        // flag during build.
        versionCode = flutter.versionCode
        versionName = flutter.versionName
    }

    signingConfigs {
        if (hasPersonalKeystore) {
            create("personal") {
                storeFile = personalKeystore
                storePassword = keystoreProperties.getProperty("storePassword")
                keyAlias = keystoreProperties.getProperty("keyAlias")
                keyPassword = keystoreProperties.getProperty("keyPassword")
            }
        }
    }

    buildTypes {
        debug {
            // A debug build installs next to a release build and is always
            // signed with the debug key, never the release key.
            applicationIdSuffix = ".debug"
            signingConfig = signingConfigs.getByName("debug")
        }
        release {
            // -PbeettyUnsigned (or =true/=1) leaves the release APK unsigned so
            // signing can happen outside Gradle; =false/=0 signs as usual.
            val unsigned = providers.gradleProperty("beettyUnsigned").orNull
                ?.trim()?.lowercase()
                ?.let { it.isEmpty() || it == "true" || it == "1" } == true
            signingConfig = when {
                unsigned -> null
                hasPersonalKeystore -> signingConfigs.getByName("personal")
                else -> signingConfigs.getByName("debug")
            }
        }
    }

    // AGP 9 ignores ABI filters declared on a build type, so drop the other
    // ABIs from the release variant directly. Debug variants keep the Flutter
    // defaults so emulators still work.
    androidComponents {
        onVariants(selector().withBuildType("release")) { variant ->
            if (!packageAllAbis) {
                variant.packaging.jniLibs.excludes.addAll(
                    listOf("lib/armeabi-v7a/**", "lib/x86_64/**"),
                )
            }
        }
    }
}

kotlin {
    compilerOptions {
        jvmTarget = org.jetbrains.kotlin.gradle.dsl.JvmTarget.JVM_17
    }
}

flutter {
    source = "../.."
}

dependencies {
    coreLibraryDesugaring("com.android.tools:desugar_jdk_libs:2.1.5")
}
