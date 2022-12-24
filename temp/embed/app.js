const videoContainer = document.querySelector(".video-container");
const video = document.querySelector(".video-container video");

const controlsContainer = document.querySelector(
  ".video-container .controls-container"
);

const titleSerie = document.querySelector(
  ".video-container .controls p.title .series"
);

const titleEpisode = document.querySelector(
  ".video-container .controls p.title .episode"
);

const playPauseButton = document.querySelector(
  ".video-container .controls button.play-pause"
);
const rewindButton = document.querySelector(
  ".video-container .controls button.rewind"
);
const fastForwardButton = document.querySelector(
  ".video-container .controls button.fast-forward"
);
const volumeButton = document.querySelector(
  ".video-container .controls button.volume"
);
const nextButton = document.querySelector(
  ".video-container .controls button.next"
);
const fullScreenButton = document.querySelector(
  ".video-container .controls button.full-screen"
);
const speedButton = document.querySelector(
  ".video-container .controls button.speed"
);
const speedRange = document.querySelector(
  ".video-container .controls button.speed .range .input"
);
const speedRangeValue = document.querySelector(
  ".video-container .controls button.speed .range .value"
);
const playButton = playPauseButton.querySelector(".playing");
const pauseButton = playPauseButton.querySelector(".paused");
const fullVolumeButton = volumeButton.querySelector(".full-volume");
const mutedButton = volumeButton.querySelector(".muted");
const maximizeButton = fullScreenButton.querySelector(".maximize");
const minimizeButton = fullScreenButton.querySelector(".minimize");

const progressBar = document.querySelector(
  ".video-container .progress-controls .progress-bar"
);
const watchedBar = document.querySelector(
  ".video-container .progress-controls .progress-bar .watched-bar"
);
const playHead = document.querySelector(
  ".video-container .progress-controls .progress-bar .playhead"
);
const timeLeft = document.querySelector(
  ".video-container .progress-controls .time-remaining"
);

let controlsTimeout;
controlsContainer.style.opacity = "0";
watchedBar.style.width = "0";
pauseButton.style.display = "none";
mutedButton.style.display = "none";
minimizeButton.style.display = "none";

nextButton.addEventListener("click", () => {
  video.src = `${video.src.split("/")[4]}/${
    video.src.split("/")[5]
  }/${video.src.split("/")[6]}/${
    video.src.split("/")[7]
  }/${video.src.split("/")[8]}/${
    `[${video.src.split("/")[8].replace("Season%20", "S0")} E000${
      Number(
        video.src.split("/")[9].split("%20")[6].replace(".mp4", "")
      ) + 1
    }] ${video.src.split("/")[7]} ${
      video.src.split("/")[8]
    } Episode 000${
      Number(
        video.src.split("/")[9].split("%20")[6].replace(".mp4", "")
      ) + 1
    }.mp4`
  }`;
});

window.onload = () => {
  titleSerie.textContent = video.src.split("/")[7];
  titleEpisode.textContent =
    "E" +
    Number(
      video.src.split("/")[9].split("%20")[6].replace(".mp4", "")
    );
};

speedButton.addEventListener("click", () => {
  if (speedRangeValue.textContent === Number(1).toString()) {
    speedRangeValue.textContent = 0.25;
  } else {
    speedRangeValue.textContent = "error";
  }
});

speedRange.addEventListener("input", () => {
  video.playbackRate = speedRange.value / 10;
  speedRangeValue.textContent = speedRange.value / 10;
});

const displayControls = () => {
  controlsContainer.style.opacity = "1";
  document.body.style.cursor = "initial";
  if (controlsTimeout) {
    clearTimeout(controlsTimeout);
  }
  controlsTimeout = setTimeout(() => {
    controlsContainer.style.opacity = "0";
    document.body.style.cursor = "none";
  }, 5000);
};

const playPause = () => {
  if (video.paused) {
    video.play();
    playButton.style.display = "none";
    pauseButton.style.display = "";
  } else {
    video.pause();
    playButton.style.display = "";
    pauseButton.style.display = "none";
  }
};

video.addEventListener("pause", () => {
  playButton.style.display = "";
  pauseButton.style.display = "none";
});

video.addEventListener("play", () => {
  playButton.style.display = "none";
  pauseButton.style.display = "";
});

const toggleMute = () => {
  video.muted = !video.muted;
  if (video.muted) {
    fullVolumeButton.style.display = "none";
    mutedButton.style.display = "";
  } else {
    fullVolumeButton.style.display = "";
    mutedButton.style.display = "none";
  }
};

const toggleFullScreen = () => {
  if (!document.fullscreenElement) {
    videoContainer.requestFullscreen();
  } else {
    document.exitFullscreen();
  }
};

document.addEventListener("fullscreenchange", () => {
  if (!document.fullscreenElement) {
    maximizeButton.style.display = "";
    minimizeButton.style.display = "none";
  } else {
    maximizeButton.style.display = "none";
    minimizeButton.style.display = "";
  }
});

document.addEventListener("keydown", (event) => {
  if (event.code === "Space") {
    playPause();
  }

  if (event.code === "KeyM") {
    toggleMute();
  }

  if (event.code === "KeyF") {
    toggleFullScreen();
  }

  if (event.code === "ArrowLeft") {
    video.currentTime -= 10;
  }

  if (event.code === "ArrowRight") {
    video.currentTime += 10;
  }

  displayControls();
});

document.addEventListener("mousemove", () => {
  displayControls();
});

video.addEventListener("timeupdate", () => {
  watchedBar.style.width = (video.currentTime / video.duration) * 100 + "%";
  // TODO: calculate hours as well...
  const totalSecondsRemaining = video.duration - video.currentTime;
  // THANK YOU: BEGANOVICH
  const time = new Date(null);
  time.setSeconds(totalSecondsRemaining);
  let hours = null;

  if (totalSecondsRemaining >= 3600) {
    hours = time.getHours().toString().padStart("2", "0");
  }

  let minutes = time.getMinutes().toString().padStart("2", "0");
  let seconds = time.getSeconds().toString().padStart("2", "0");

  timeLeft.textContent = `${hours ? hours : "00"}:${minutes}:${seconds}`;
});

progressBar.addEventListener("click", (event) => {
  const pos =
    (event.pageX -
      (progressBar.offsetLeft + progressBar.offsetParent.offsetLeft)) /
    progressBar.offsetWidth;
  video.currentTime = pos * video.duration;
});

playPauseButton.addEventListener("click", playPause);

rewindButton.addEventListener("click", () => {
  video.currentTime -= 10;
});

fastForwardButton.addEventListener("click", () => {
  video.currentTime += 10;
});

volumeButton.addEventListener("click", toggleMute);
fullScreenButton.addEventListener("click", toggleFullScreen);
video.addEventListener("click", playPause);
video.addEventListener("dblclick", toggleFullScreen);
