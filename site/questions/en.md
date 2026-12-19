# Questions and answers

Short answers to what people ask about using one PC on every screen.

## On the TV

### How do I play my PC's Steam games on the TV?

Stream the PC to the TV. The games stay on the PC and run there. The TV only shows the picture, so it needs no console and no games of its own.

1. Install Orrery on your Windows PC.
2. Install the free app Moonlight from the TV's app store.
3. In Orrery, choose **Add a device** and enter the 4 digits that the TV shows.
4. Choose Steam in Moonlight. Steam opens in Big Picture mode, and a gamepad connected to the TV controls it.

Steam has to be installed on the PC.

### Which TVs work?

Android TV, Google TV and Apple TV, with the Moonlight app from their store. A Google TV stick or an Apple TV box brings it to any other TV with HDMI.

### Is streaming fast enough for games?

For most games, yes. A recent graphics card prepares a frame in a few milliseconds, and a good home network adds little. Two things help the most: connect the PC to the router by cable, and turn on the TV's game mode. For competitive shooters, a screen at the PC remains the better choice.

### What can I do when the picture stutters?

Open the device in Orrery and choose **Find out**. Orrery looks at the last stream and tells you whether the PC, the network or the device was slow, and what to change. The most common cause is Wi-Fi: put the PC on a cable, or move the device to 5 GHz Wi-Fi.

## Other screens, other places

### Can a tablet or an old laptop be a second monitor?

Yes. Install Moonlight on it, add it in Orrery and choose **One more screen**. Windows then treats it as one more monitor beside your own, without a cable.

### How do I use my home PC from somewhere else?

Choose **At home and away** when you install Orrery, or turn it on later in the settings. Your devices then reach the PC through Tailscale, an encrypted private network. You do not open a port on your router.

The PC has to be on and awake. Orrery can keep it awake, but it cannot wake a PC that sleeps.

### Can a friend use my PC on their TV?

Yes. Share the PC with their own Tailscale account, which reaches this PC and nothing else of yours. Orrery shows the steps. Give their TV only a gamepad, and choose the day on which the access ends.

### Can my phone be the keyboard and mouse of the PC?

Yes. Allow it once in Orrery on the PC. Orrery's page on the phone then has a touchpad, a keyboard and dictation, which is handy when the PC's picture is on the TV. The PC shows who is in control and can stop it at any time.

## A slow TV, and AI

### Why is my Google TV slow, and what helps?

Many TVs have little memory, and apps that came with them start by themselves and fill it. Turning off the ones you never use helps the most. A restart and more free storage help too.

Orrery reads the TV's memory, storage and apps, and your AI explains which of them you can do without.

### How do I clean up a Google TV with Claude Code?

1. Turn on USB debugging on the TV. Orrery shows where to find it.
2. Open the TV in Orrery, choose **Connect** and accept the question on the TV.
3. Install the add-on **Clear out a TV** and choose **Hand it to your AI**.
4. Tell Claude Code what you use the TV for. It explains every other app and asks Orrery to turn off the ones you can do without.
5. Approve the request in Orrery. It lists the exact names, at most 10 at a time.

After each round, Claude Code checks that the home screen and the keyboard still work. Turn USB debugging off again when you are done.

### Can this break my TV?

It is made to be undone. Apps are turned off, not deleted, and Orrery can turn each one back on. The TV is not rooted. Orrery refuses to turn off what the TV needs to work, such as its home screen and keyboard, and nothing changes before you approve it.

### Which AI can I use?

Claude Code, or any other AI that supports the Model Context Protocol (MCP). It runs on your PC under your own account. Orrery itself contains no AI and sends nothing to one.

## Choosing

### How is Orrery different from Moonlight and Sunshine?

It builds on them. Moonlight is the app on each screen. Vibepollo, a relative of Sunshine, is the engine on the PC. Orrery sets them up and adds what is missing for a whole home: rights and end dates for each device, a page for your phone, the connection from other places, a diagnosis for slow streams, and add-ons for your AI.

If you enjoy setting up Sunshine by hand and have one screen, you do not need Orrery.

### Orrery, Steam Link, Parsec or Chrome Remote Desktop?

It depends on the screen and on what you do there.

| | Orrery | Steam Link | Parsec | Chrome Remote Desktop |
| --- | --- | --- | --- | --- |
| App for TVs | Android TV, Google TV, Apple TV | Android TV, Apple TV | none | none |
| App for iPhone and iPad | yes | yes | none | yes |
| Works in a browser | no | no | yes | yes |
| Price | free, open source | free | free for personal use, more with a subscription | free |
| Best for | a whole home of screens, and the AI that looks after them | Steam games only | working from another computer | quick help on someone's computer |

From the makers' own pages, December 2026.

### When should I choose something else?

- Your main computer runs macOS or Linux. Orrery needs a Windows PC.
- You want to connect from a browser without installing an app.
- You need to copy files or the clipboard between the computers. Orrery leaves that out on purpose.

## Privacy, price and the PC

### Does my picture go through someone else's server?

At home, no. It goes from the PC to the screen over your own network. From elsewhere, Tailscale connects the two directly wherever it can. Some networks do not allow that, and the picture then passes through a Tailscale server, encrypted, so that nobody there can see it. Orrery shows which of the two it is. It has no servers, no account and no telemetry.

### What does it cost?

Nothing. Orrery is open source under the Apache License 2.0. Moonlight and Vibepollo are free too, and Tailscale has a free plan for personal use.

### Which PC do I need?

Windows 10 or 11, 64-bit, and a graphics card with a video encoder, which nearly all cards of the last ten years have. The Home edition of Windows is fine. An RTX 3060 is enough for 4K at 120 frames per second, and a GTX 1060 for 4K at 60.

### I already use Sunshine, Apollo or Vibepollo. What happens to it?

Orrery keeps it, with all devices that are paired. You can go on using it as before.
