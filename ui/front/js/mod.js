setTimeout(function() {
    document.getElementById('mod').firstElementChild.firstElementChild.innerHTML=`
    </br>
    <div class="text-4xl"> {{.Recommend_a_few_useful_game_trainers}}</div>
    
    </br>
    <div class="gap-2.5 z-20">
        <a onClick="ipc.emit('openUrl',['https://www.wemod.com?channel=lgt'])" href="#">https://www.wemod.com</a>
        </br>
        </br>
    </div>
    
    </br>
    <a onClick="ipc.emit('openUrl',['mailto://LuckyGameTools@gmail.com'])" 
        class="z-20 text-emerald-500 underline decoration-sky-500 decoration-wavy underline-offset-8 hover:scale-110" href="#">{{.Business_cooperation}}:
        <label class="will-change-auto select-all transition ease-in-out duration-700 hover:scale-125  hover:cursor-text"  title="Ctrl+C">LuckyGameTools@gmail.com</label>
    </a>
    <img class="opacity-25 rounded-full top-1 absolute z-10 pointer-events-none" src="https://steamuserimages-a.akamaihd.net/ugc/2219773078073640177/D78C04315AE998980F4362319964951B19B69F6F/?imw=5000&imh=5000&ima=fit&impolicy=Letterbox&imcolor=%23000000&letterbox=false">
    <div class="whitespace-pre">
⬜️⬜️⬛️⬛️⬜️⬜️⬜️⬛️⬛️⬜️⬜️
⬜️⬛️🟥🟥⬛️⬜️⬛️🟥🟥⬛️⬜️
⬛️🟥🟥🟥🟥⬛️🟥🟥🟥🟥⬛️
⬛️🟥🟥🟥🟥🟥🟥🟥🟥🟥⬛️
⬛️🟥🟥🟥🟥🟥🟥🟥🟥🟥⬛️
⬜️⬛️🟥🟥🟥🟥🟥🟥🟥⬛️⬜️
⬜️⬜️⬛️🟥🟥🟥🟥🟥⬛️⬜️⬜️
⬜️⬜️⬜️⬛️🟥🟥🟥⬛️⬜️⬜️⬜️
⬜️⬜️⬜️⬜️⬛️🟥⬛️⬜️⬜️⬜️⬜️
⬜️⬜️⬜️⬜️⬜️⬛️⬜️⬜️⬜️⬜️⬜️
    </div>
    `
},10)

