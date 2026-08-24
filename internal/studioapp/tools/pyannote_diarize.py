import contextlib
import json
import sys
import wave


def fail(message):
    print(json.dumps({"error": str(message)}, ensure_ascii=False))
    return 1


def audio_duration_seconds(path):
    try:
        with contextlib.closing(wave.open(path, "rb")) as handle:
            frames = handle.getnframes()
            rate = handle.getframerate()
            if rate > 0:
                return frames / float(rate)
    except Exception:
        return 0.0
    return 0.0


def iter_speaker_turns(output):
    annotation = getattr(output, "exclusive_speaker_diarization", None)
    if annotation is None:
        annotation = getattr(output, "speaker_diarization", None)
    if annotation is None:
        annotation = output

    if hasattr(annotation, "itertracks"):
        for turn, _, speaker in annotation.itertracks(yield_label=True):
            yield turn, speaker
        return

    for item in annotation:
        if len(item) == 2:
            turn, speaker = item
        elif len(item) >= 3:
            turn, speaker = item[0], item[-1]
        else:
            continue
        yield turn, speaker


def main():
    try:
        payload = json.load(sys.stdin)
    except Exception as exc:
        return fail(f"invalid input JSON: {exc}")

    audio_path = str(payload.get("audioPath") or "").strip()
    model = str(payload.get("model") or "pyannote/speaker-diarization-community-1").strip()
    token = str(payload.get("token") or "").strip()
    device = str(payload.get("device") or "auto").strip().lower()
    num_speakers = int(payload.get("numSpeakers") or 2)

    if not audio_path:
        return fail("audioPath is required")
    if not token and not model.startswith(("/", ".", "\\")):
        return fail("Hugging Face token is required")

    try:
        import torch
        from pyannote.audio import Pipeline
    except Exception as exc:
        return fail(
            "pyannote.audio/torch are not available in this Python environment. "
            f"Install pyannote.audio and PyTorch first. Details: {exc}"
        )

    try:
        if token:
            pipeline = Pipeline.from_pretrained(model, token=token)
        else:
            pipeline = Pipeline.from_pretrained(model)
    except TypeError:
        try:
            pipeline = Pipeline.from_pretrained(model, use_auth_token=token)
        except Exception as exc:
            return fail(f"failed to load PyAnnote model. Accept Hugging Face model terms and check token. Details: {exc}")
    except Exception as exc:
        return fail(f"failed to load PyAnnote model. Accept Hugging Face model terms and check token. Details: {exc}")

    device_used = "cpu"
    try:
        if device == "cuda":
            if not torch.cuda.is_available():
                return fail("CUDA requested but torch.cuda.is_available() is false")
            pipeline.to(torch.device("cuda"))
            device_used = "cuda"
        elif device == "auto" and torch.cuda.is_available():
            pipeline.to(torch.device("cuda"))
            device_used = "cuda"
    except Exception as exc:
        return fail(f"failed to move PyAnnote pipeline to {device}: {exc}")

    try:
        output = pipeline(audio_path, num_speakers=num_speakers)
    except Exception as exc:
        return fail(f"PyAnnote diarization failed: {exc}")

    utterances = []
    for turn, speaker in iter_speaker_turns(output):
        start_ms = max(0, int(round(float(turn.start) * 1000.0)))
        end_ms = max(start_ms, int(round(float(turn.end) * 1000.0)))
        if end_ms <= start_ms:
            continue
        utterances.append({
            "speaker": str(speaker),
            "start": start_ms,
            "end": end_ms,
            "text": "",
        })

    utterances.sort(key=lambda item: (item["start"], item["end"], item["speaker"]))
    result = {
        "model": model,
        "deviceUsed": device_used,
        "audioDuration": audio_duration_seconds(audio_path),
        "utterances": utterances,
    }
    print(json.dumps(result, ensure_ascii=False))
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
