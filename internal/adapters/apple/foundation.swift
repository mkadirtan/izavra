// foundation.swift - C-callable shim over the FoundationModels framework.
//
// Exports plain C symbols via @_cdecl, compiled into libbridge.a by the
// Makefile alongside bridge.swift, which sdk.go links against.
// All returned strings are strdup'd and must be released with free().

import Foundation
#if canImport(FoundationModels)
import FoundationModels
#endif

// Carries the result across the concurrency boundary. Access is sequenced by
// the semaphore in foundation_infer: writes happen-before signal, reads after wait.
private final class InferenceBox: @unchecked Sendable {
    var text: String?
    var error: String?
}

@_cdecl("foundation_is_available")
public func foundation_is_available() -> Int32 {
    #if canImport(FoundationModels)
    if #available(macOS 26.0, *) {
        if case .available = SystemLanguageModel.default.availability {
            return 1
        }
    }
    #endif
    return 0
}

@_cdecl("foundation_infer")
public func foundation_infer(
    _ instructions: UnsafePointer<CChar>?,
    _ prompt: UnsafePointer<CChar>?,
    _ maxTokens: Int32,
    _ outText: UnsafeMutablePointer<UnsafeMutablePointer<CChar>?>?,
    _ outError: UnsafeMutablePointer<UnsafeMutablePointer<CChar>?>?
) -> Int32 {
    guard let outText, let outError else { return 0 }
    outText.pointee = nil
    outError.pointee = nil

    #if canImport(FoundationModels)
    guard #available(macOS 26.0, *) else {
        outError.pointee = strdup("on-device AI requires macOS 26 or later")
        return 0
    }

    if case .unavailable(let reason) = SystemLanguageModel.default.availability {
        outError.pointee = strdup("on-device model unavailable: \(describe(reason))")
        return 0
    }

    guard let prompt else {
        outError.pointee = strdup("empty prompt")
        return 0
    }
    let promptText = String(cString: prompt)
    let instructionsText = instructions.map { String(cString: $0) } ?? ""

    let box = InferenceBox()
    let sem = DispatchSemaphore(value: 0)

    // respond(to:) is async-only; the caller (a Go thread entering through cgo)
    // is synchronous, so block it on a semaphore. The Task runs on the Swift
    // cooperative pool, not on the blocked thread, so this cannot deadlock.
    Task.detached {
        defer { sem.signal() }
        do {
            let session = instructionsText.isEmpty
                ? LanguageModelSession()
                : LanguageModelSession(instructions: instructionsText)
            let options = GenerationOptions(
                maximumResponseTokens: maxTokens > 0 ? Int(maxTokens) : nil
            )
            let response = try await session.respond(to: promptText, options: options)
            box.text = response.content
        } catch {
            box.error = "\(error)"
        }
    }
    sem.wait()

    if let text = box.text {
        outText.pointee = strdup(text)
        return 1
    }
    outError.pointee = strdup(box.error ?? "inference failed")
    return 0
    #else
    outError.pointee = strdup("built without FoundationModels framework")
    return 0
    #endif
}

#if canImport(FoundationModels)
@available(macOS 26.0, *)
private func describe(_ reason: SystemLanguageModel.Availability.UnavailableReason) -> String {
    switch reason {
    case .deviceNotEligible:
        return "this device does not support Apple Intelligence"
    case .appleIntelligenceNotEnabled:
        return "enable Apple Intelligence in System Settings"
    case .modelNotReady:
        return "the model is still downloading, try again shortly"
    @unknown default:
        return "unknown reason"
    }
}
#endif
