// RecordControls.tsx
import React, { useState } from "react";
import { Start, Stop } from "../bindings/buoyancy/backend/app/screenrecord";

const RecordControls: React.FC = () => {
  const [isRecording, setIsRecording] = useState(false);

  const handleStart = async () => {
    try {
      await Start();
      console.log("Recording started");
      setIsRecording(true);
    } catch (error) {
      console.error("Failed to start recording:", error);
    }
  };

  const handleStop = async () => {
    try {
      await Stop();
      console.log("Recording stopped");
      setIsRecording(false);
    } catch (error) {
      console.error("Failed to stop recording:", error);
    }
  };

  return (
    <div className="record-controls">
      <button onClick={handleStart} disabled={isRecording}>
        Start Recording
      </button>
      <button onClick={handleStop} disabled={!isRecording}>
        Stop Recording
      </button>
    </div>
  );
};

export default RecordControls;