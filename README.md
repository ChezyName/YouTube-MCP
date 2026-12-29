<p align="center">
  <b><font size="6">YouTube MCP</font></b>
</p>

<p align="center">
  <img src="https://img.shields.io/github/v/release/ChezyName/YouTube-MCP"/>
    <img src="https://img.shields.io/badge/License-MIT-yellow.svg"/>
    <img src="https://img.shields.io/badge/platform-Windows%20|%20Mac%20|%20Linux-orange">
</p>


<p align="center">
  <a href="#about"> About </a> |
  <a href="#getting-started"> Getting Started </a> |
  <a href="#tools"> Tools </a>
</p>

---


## About
YouTube MCP is a small program designed to be used by desktop AI clients such as [OpenCode](https://opencode.ai/) to allow AI agents to **READ ONLY** the stats of your YouTube Channel including analytics - such as AVD, AVP, Views, Subscribers, and more.

> This program does not write to your channel, <br/>
> does not touch, read, write monetization data. <br/>
> All data is controlled by you, with everything working through your machine.

## Getting Started
### OAuth and Credentials
> These are required for both the Installer or Manual Installation.

1. Create a new application on [Google Developer Console](https://console.cloud.google.com/)
2. Enable the [YouTube Data API](https://console.cloud.google.com/marketplace/product/google/youtube.googleapis.com)
3. Enable the [YouTube Analytics API](https://console.cloud.google.com/apis/library/youtubeanalytics.googleapis.com)
4. Enable the [YouTube Reporting API](https://console.cloud.google.com/apis/library/youtubereporting.googleapis.com) for thumbnail impressions and CTR
5. Create an [OAuth Screen](https://console.cloud.google.com/auth/overview)
   1. **App Information:** N/A
   2. **Audience:** External
   3. **Contact Information:** N/A
   4. **Finish:** Accept the agreement
6. Create an [OAuth Client](https://console.cloud.google.com/auth/clients)
   1. **Application Type:** Web Application
   2. **Name:** Whatever you want, ie: "YouTube MCP"
   3. **Authorized Redirect URIs:** `http://localhost:9999/callback`
7. Add Yourself as [Test User](https://console.cloud.google.com/auth/audience)
8. [Publish your app](https://console.cloud.google.com/auth/audience) as to not have your Token-Refresh not reset after 7 days
   1. Set it as Production
> **Note:** You should save the ClientID and the ClientSecret someplace secret, You can always create a new secret

9. Create [YouTube API Key](https://console.cloud.google.com/apis/credentials)
   1. **Name:** Whatever you want
   2. **API Restrictions:** YouTube Data API v3, YouTube Analytics API
   3. Create and save API Key
10. Run the installer script, it will ask you to write the Client ID, Client Secret, and YouTube API Key. *(or install manually)*

### Installer
> This is the recommended option; You can still download without it but requires more work with the token-grabber and the YouTube MCP executables.

Running the Installer requires Admin privileges due to how windows 'sees' it, It would say no published because its built in house, If you do not trust it, just manually install it.


### Manual Installation
> You need GoLang for this.

For this, its recommended to download the GitHub repo and manually run the token-grabber directory,

`go run .\cwd\token-getter\`

Which will ask you for ClientID and ClientSecret,
then it would auto-open the browser to setup the RefreshToken which is needed for the Private API,

Manually setting up the Config is simple JSON.
Its located in 

* **On Unix systems:** [$XDG_CONFIG_HOME](https://specifications.freedesktop.org/basedir-spec/basedir-spec-latest.html) if non-empty, else $HOME/.config.
* **On Mac OS:** $HOME/Library/Application Support.
* **On Windows:** %AppData%.

Create a new folder for the YouTubeMCP in `HomeDirectory/YouTube-MCP/`,
Then create a file `config.json` which would have this schema:
``` jsonc
{
  "YOUTUBE_API": "YOUTUBE_API_KEY",
  "YOUTUBE_REFRESH_TOKEN": "REFRESH FROM TOKEN-GRABBER OR INSTALLER",
  "ChannelHandle": "YOUTUBE HANDLE WITHOUT '@'",
  "YOUTUBE_CLIENT_ID": "CLIENT ID FROM GOOGLE DEVELOPER CONSOLE",
  "YOUTUBE_CLIENT_SECRET": "CLIENT SECRET FROM GOOGLE DEVELOPER CONSOLE",
  "ALLOW_COMPETITORS": true,  // If you want to allow the MCP to edit your list of competitors / inspiration
  "ALLOW_WORKSPACE": true     // If you want to allow the MCP to create/edit files for plans and goals
}
```

Finally, install the version of the MCP you wish to have, an put the executable anywhere
as long as the AI agent can access it, recommended same folder as *config.json*

### Connecting to an AI
Each AI app is different but the main way to connect the MCP is just a path to the binary, for example

> Mac & Linux users: Run the installer script — it will configure the correct path for your system automatically.

** [OpenCode](https://opencode.ai/) example**
``` json
  "mcpServers": {
    "YouTube": {
      "command": "C:\\AppData\\Roaming\\YouTube-MCP\\YouTube-MCP.exe"
    }
  },
```


## Tools
These are the available tools that the MCP exposes for AI agents to use.
The assumption is that the AI would automatically use these tools based on your request.

### Examples
Use it as if AI has the context of your content with questions such as the following:

  * "Give me a detailed overview of my latest video's performance, especially the retention by the transcript."
  * "Compare my latest short to my top 3 best shorts"
  * "On my latest video, where are viewers dropping the video the most?"
  * "Can you compare my latest longform video to a popular video of the same niche?"

There will always be some prompts the AI cannot fulfil, but for what this tool is designed to do - read the data of your Channel, it should help creators analyze their videos and see where they need to improve.

### API
> 🌐 Public: Requires the YouTube API Key Only <br/>
> 🔒 Private: Request the YouTube OAuth and Refresh Token <br/>

> **Range Format:** "30" (last 30 days), "365" (last year), 
> "lifetime" (all time), or "YYYY-MM-DD/YYYY-MM-DD" for custom ranges. <br/>
> Applies to get_top_videos, get_channel_analytics, and get_video_analytics.

> **Thumbnail Impressions and CTR:** `get_channel_analytics` and `get_video_analytics` include an `impressions` section from the YouTube Reporting API reach report. Reporting is asynchronous and daily; the first report can take 24-48 hours after the job is created. CTR is returned as a 0-1 fraction and as a 0-100 percentage. Check the section's `status` (`pending`, `ok`, `partial`, or `unavailable`) and `message` for availability details. Enable the YouTube Reporting API in your Google Cloud project before using these fields.

> **Competitors:** Requires `ALLOW_COMPETITORS` enabled in config. <br/>
> **Workspace:** Requires `ALLOW_WORKSPACE` enabled in config. <br/>


| Tool Name | Type | Description | Returns |
| :--- | :---: | :--- | :--- |
| `mcp_check`  | 🔒 Private </br> 🌐 Public | Verifies the MCP is running correctly, can be used to verify installation and tool | Auth Check Struct |
| `all_videos` | 🌐 Public | Returns a list of all public videos on the channel, including basic data. Can specify shortform, longform, or both. | List of Videos: id, title, description, thumbnail, published_at, content_type |
| `get_video` | 🌐 Public | Gets detailed information for a single video. | ID, Title, Description, Thumbnail, PublishedAt, Duration, Views, Likes, Dislikes, CommentCount |
| `get_video_comments` | 🌐 Public | Gets a limited number of comments from a specific video. | Author, Text, LikeCount, PublishedAt, UpdatedAt, Comment ID |
| `get_video_transcript` | 🌐 Public | Returns a structured list of the video transcript. | Array of transcript with text and timestamps |
| `get_top_videos` | 🌐 Public | Returns a list of top videos given a date range, limit and content_type (defaults to lifetime, top 10, both long and short form content). Optional ChannelHandle to retrieve top videos from a specified creator | Basic: Name, Description, Likes · Detailed: adds Views, Duration, PublishedAt, CommentCount |
| `search_video` | 🌐 Public  | Searches for videos given a query (supports basic or detailed view). | Array of Basic or Detailed Video Data |
| `channel_by_id` | 🌐 Public | Gets public information for a channel given the channels handle IE: `@MrBeast`. | Name, Handle, Banner, Icon, Description |
| `my_channel` | 🌐 Public | Gets public information for a user's (self) channel. | Name, Handle, Banner, Icon, Description |
| `get_channel_analytics`| 🔒 Private | Gets channel analytics for a date range (defaults to 30 days). | Views, Engaged views, Watch time, AVD, Engagement, Thumbnail impressions and CTR, Cards, Playlists, Subscriber growth, Demographics, Traffic sources, Playback locations, Content types, Daily breakdown |
| `get_video_analytics`  | 🔒 Private | Gets video-specific analytics for a date range (defaults to last 30 days). | Views, Engaged views, Watch time, AVD, Engagement, Thumbnail impressions and CTR, Cards, Playlists, Subscriber growth, Demographics, Traffic sources, Playback locations, Content types, Geography, Devices, Daily breakdown, Retention Graph, Drop points |
| `competitors_list` | Competitor | Lists the saved competitor channels. | Competitor names and tags |
| `add_competitor` | Competitor | Adds a competitor channel by handle, with optional tags. | None on success |
| `remove_competitor` | Competitor | Removes a saved competitor channel by handle. | None on success |
| `get_goals` | Workspace | Gets the yearly goals for a specified year. | Subscriber goal, views goal, and custom goals with reached status |
| `set_goal` | Workspace | Creates or updates a yearly goal. Use `subscribers` or `views` for built-in goals, or any other key for a custom goal. | Updated goals for the year |
| `get_video_plan` | Workspace | Gets a video plan for a specified year and video name. | Title, description, and notes |
| `set_video_plan` | Workspace | Creates or updates a video plan for a specified year and video name. | Updated video plan |
| `get_video_plans_by_year` | Workspace | Lists the number and names of video plans for a specified year. | Year, count, and video plan names |

---
<p align="center">
© 2026 ChezyName
</p>
