import { useCallback, useEffect, useRef, useState } from 'react';

export type CameraStatus = 'starting' | 'ready' | 'denied' | 'unavailable';

type ImageCaptureLike = { takePhoto(settings?: { imageOrientation?: number }): Promise<Blob> };

/** Runs the phone's back camera in a video element and takes photos from it. */
export function useCamera() {
    const videoRef = useRef<HTMLVideoElement>(null);
    const stream = useRef<MediaStream | null>(null);
    const [status, setStatus] = useState<CameraStatus>('starting');

    const stop = useCallback(() => {
        stream.current?.getTracks().forEach((track) => track.stop());
        stream.current = null;
    }, []);

    const start = useCallback(async () => {
        stop();
        setStatus('starting');

        if (!navigator.mediaDevices?.getUserMedia) {
            setStatus('unavailable');

            return;
        }

        try {
            // The back camera, at the largest size the phone offers, so a photo
            // keeps enough detail for the storefront.
            const opened = await navigator.mediaDevices.getUserMedia({
                audio: false,
                video: { facingMode: { ideal: 'environment' }, width: { ideal: 1920 }, height: { ideal: 1920 } },
            });
            stream.current = opened;

            const video = videoRef.current;
            if (video) {
                video.srcObject = opened;
                video.muted = true;
                await video.play().catch(() => undefined);
            }

            setStatus('ready');
        } catch (failure) {
            stop();
            setStatus(failure instanceof DOMException && failure.name === 'NotAllowedError' ? 'denied' : 'unavailable');
        }
    }, [stop]);

    const capture = useCallback(async (): Promise<Blob> => {
        const track = stream.current?.getVideoTracks()[0];
        const takePhoto = (window as unknown as { ImageCapture?: new (track: MediaStreamTrack) => ImageCaptureLike })
            .ImageCapture;

        // Android hands the camera's full resolution to ImageCapture; where it is
        // missing (iPhones), the current frame of the video is the photo.
        if (track && takePhoto) {
            try {
                return await new takePhoto(track).takePhoto();
            } catch {
                // Fall through to the frame below.
            }
        }

        const video = videoRef.current;
        if (!video || video.videoWidth === 0) {
            throw new Error('La cámara aún no está lista. Espera un instante y vuelve a intentar.');
        }

        const canvas = document.createElement('canvas');
        canvas.width = video.videoWidth;
        canvas.height = video.videoHeight;
        canvas.getContext('2d')?.drawImage(video, 0, 0);

        const frame = await new Promise<Blob | null>((resolve) => canvas.toBlob(resolve, 'image/jpeg', 0.92));
        if (!frame) {
            throw new Error('No se pudo tomar la foto.');
        }

        return frame;
    }, []);

    useEffect(() => () => stop(), [stop]);

    return { videoRef, status, start, capture };
}
