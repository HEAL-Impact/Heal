"use client";
import { DailyProvider } from "@daily-co/daily-react";
import { useEffect, useState } from "react";

/** True when the browser can make WebRTC calls and use the camera and microphone. */
function supportsWebRTC(): boolean {
  try {
    const hasPeerConnection = !!(
      window.RTCPeerConnection ||
      (window as any).webkitRTCPeerConnection ||
      (window as any).mozRTCPeerConnection ||
      (window as any).RTCIceGatherer
    );
    const hasGetUserMedia = !!navigator.mediaDevices?.getUserMedia;
    return hasPeerConnection && hasGetUserMedia;
  } catch (error) {
    console.warn("WebRTC support check failed:", error);
    return false;
  }
}

/**
 * Sets up Daily for the video call with Nia. Some mobile browsers lack WebRTC
 * and Daily throws when it starts there, so Daily is only started in the browser
 * after a support check. Without it, children render with no Daily client
 * (useDaily() returns null, which the video screens handle).
 */
export default function DailyClientProvider({ children }: { children: React.ReactNode }) {
  const [supported, setSupported] = useState<boolean | null>(null);

  useEffect(() => {
    setSupported(supportsWebRTC());
  }, []);

  if (!supported) {
    return <>{children}</>;
  }

  return <DailyProvider>{children}</DailyProvider>;
}
