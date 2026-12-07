This is a work in progress program for a DnD dashboard. 

The finished version will include Light discovery, sound effect controls, and scence creations. It is written primarly in Go, and is using Fyne https://github.com/fyne-io/fyne to create a basic UI, and WizGo https://github.com/achetronic/wizgo for the basic connection and 
discovery of lights.

Currently this is a heavy work in progress, only the adding of lights is finished, but the basic structure of the workflow / scene system is in place. This is a rough draft so everything is subject to change.

### Architecture

The current architecture design is to utilize Go funcs, to create channels that run through a set of workflows stored as a domain specific languge until either manually stopped, or a final step is reached. The UI is mainly designed to construct said scenes, including 
setting colors, timers, delays and sound effects to be played. Eventually it will also include a main screen to play your saved scenes.





