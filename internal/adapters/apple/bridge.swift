// bridge.swift - C-callable shim over AVFoundation, Speech, and AVSpeechSynthesizer.
//
// Exports plain C symbols via @_cdecl, compiled into libbridge.a by the
// Makefile alongside foundation.swift, which sdk.go links against.
// All returned strings are strdup'd and must be released with free().

import AVFAudio
import AVFoundation
import Foundation
import Speech

// Module-level state. Access is sequenced by the Go-side mutex in
// Transcriber (recorder) and by AVSpeechSynthesizer's own thread safety
// (synthesizer), so plain globals are safe here.
private nonisolated(unsafe) var activeRecorder: AVAudioRecorder?

// Kept alive across calls: a local synthesizer is deallocated by ARC when
// tts_speak returns, which cuts speech off mid-utterance.
private nonisolated(unsafe) var synthesizer = AVSpeechSynthesizer()

@_cdecl("request_microphone_permission")
public func request_microphone_permission() -> Int32 {
    if AVCaptureDevice.authorizationStatus(for: .audio) == .authorized {
        return 1
    }

    let sem = DispatchSemaphore(value: 0)
    let granted = LockedValue(false)

    // Authorization prompts must run on the main queue on macOS.
    DispatchQueue.main.async {
        AVCaptureDevice.requestAccess(for: .audio) { ok in
            granted.set(ok)
            sem.signal()
        }
    }

    // Wait for the user to respond (timeout after 60 seconds).
    _ = sem.wait(timeout: .now() + 60)
    return granted.get() ? 1 : 0
}

@_cdecl("request_speech_permission")
public func request_speech_permission() -> Int32 {
    if SFSpeechRecognizer.authorizationStatus() == .authorized {
        return 1
    }

    let sem = DispatchSemaphore(value: 0)
    let granted = LockedValue(false)

    DispatchQueue.main.async {
        SFSpeechRecognizer.requestAuthorization { status in
            granted.set(status == .authorized)
            sem.signal()
        }
    }

    _ = sem.wait(timeout: .now() + 60)
    return granted.get() ? 1 : 0
}

@_cdecl("tts_speak")
public func tts_speak(_ text: UnsafePointer<CChar>?, _ voiceName: UnsafePointer<CChar>?) -> Int32 {
    guard let text else { return 0 }

    let utterance = AVSpeechUtterance(string: String(cString: text))
    utterance.rate = AVSpeechUtteranceDefaultSpeechRate

    synthesizer.speak(utterance)
    return 1
}

// MARK: - Audio Recording

@_cdecl("audio_start_recording")
public func audio_start_recording(_ filePath: UnsafePointer<CChar>?) -> Int32 {
    guard let filePath else { return 0 }

    guard AVCaptureDevice.authorizationStatus(for: .audio) == .authorized else {
        return 0
    }

    activeRecorder = nil

    let url = URL(fileURLWithPath: String(cString: filePath))
    let settings: [String: Any] = [
        AVFormatIDKey: kAudioFormatMPEG4AAC,
        AVSampleRateKey: 16000.0,
        AVNumberOfChannelsKey: 1,
        AVEncoderAudioQualityKey: AVAudioQuality.medium.rawValue,
    ]

    guard let recorder = try? AVAudioRecorder(url: url, settings: settings),
          recorder.record()
    else {
        return 0
    }

    activeRecorder = recorder
    return 1
}

@_cdecl("audio_stop_recording")
public func audio_stop_recording() -> Int32 {
    guard let recorder = activeRecorder else { return 0 }
    recorder.stop()
    activeRecorder = nil
    return 1
}

// MARK: - Speech Recognition

@_cdecl("speech_transcribe")
public func speech_transcribe(
    _ audioPath: UnsafePointer<CChar>?,
    _ language: UnsafePointer<CChar>?,
    _ outText: UnsafeMutablePointer<UnsafeMutablePointer<CChar>?>?,
    _ outConfidence: UnsafeMutablePointer<Float>?
) -> Int32 {
    guard let audioPath, let outText else { return 0 }
    outText.pointee = nil
    outConfidence?.pointee = 0

    guard SFSpeechRecognizer.authorizationStatus() == .authorized else {
        return 0
    }

    let lang = language.map { String(cString: $0) } ?? "en-US"
    guard let recognizer = SFSpeechRecognizer(locale: Locale(identifier: lang)) else {
        return 0
    }

    let url = URL(fileURLWithPath: String(cString: audioPath))
    guard let audioFile = try? AVAudioFile(forReading: url) else {
        return 0
    }

    // Partial results must be disabled: the result handler treats the first
    // final callback as the answer, and a partial result is usually empty
    // or incomplete.
    let request = SFSpeechAudioBufferRecognitionRequest()
    request.shouldReportPartialResults = false

    if let buffer = AVAudioPCMBuffer(
        pcmFormat: audioFile.processingFormat,
        frameCapacity: AVAudioFrameCount(audioFile.length)
    ), (try? audioFile.read(into: buffer)) != nil {
        request.append(buffer)
    }
    request.endAudio()

    let sem = DispatchSemaphore(value: 0)
    let outcome = LockedValue<(text: String, confidence: Float)?>(nil)

    recognizer.recognitionTask(with: request) { result, error in
        if error != nil {
            sem.signal()
            return
        }
        // Only the final result completes the wait; intermediate callbacks
        // can still arrive even without partial results.
        if let result, result.isFinal {
            let confidence: Float = result.bestTranscription.segments.isEmpty ? 0 : 0.9
            outcome.set((result.bestTranscription.formattedString, confidence))
            sem.signal()
        }
    }

    // Wait for the result (timeout after 10 seconds).
    guard sem.wait(timeout: .now() + 10) == .success, let final = outcome.get() else {
        return 0
    }

    outText.pointee = strdup(final.text)
    outConfidence?.pointee = final.confidence
    return 1
}

// Carries a value across the callback/semaphore boundary; the lock makes the
// cross-thread handoff explicit instead of relying on semaphore ordering.
private final class LockedValue<T>: @unchecked Sendable {
    private var value: T
    private let lock = NSLock()

    init(_ value: T) {
        self.value = value
    }

    func set(_ newValue: T) {
        lock.lock()
        defer { lock.unlock() }
        value = newValue
    }

    func get() -> T {
        lock.lock()
        defer { lock.unlock() }
        return value
    }
}
