let userImportAppIds = new Set();
let applicationStatus={steamEnv:false}
let chooseLeftApp=null;
let focusApp=true;

let callbackCounter = 0;
const callbacks = {};

function escapeHtml(text) {
    return text.replace(/[&"'<>]/g, (char) => {
        switch (char) {
            case '&': return '&amp;';
            case '"': return '&quot;';
            case '\'': return '&#39;';
            case '<': return '&lt;';
            case '>': return '&gt;';
            default: return char;
        }
    });
}

function NewCallBack(func){
    let funcId = callbackCounter++;
    callbacks[funcId]=function (arg1,arg2,arg3,arg4,arg5,arg6,arg7,arg8,arg9,arg10) {
        func(arg1,arg2,arg3,arg4,arg5,arg6,arg7,arg8,arg9,arg10);
        delete callbacks[funcId];
    };
    return "callbacks["+funcId+"]"
}

function disableDiv(div) {
    const elements = div.querySelectorAll("input, button, select, textarea");
    elements.forEach(element => {
        element.classList.add('cursor-not-allowed');
        element.disabled = true;
    });
}

function enableDiv(div) {
    const elements = div.querySelectorAll("input, button, select, textarea");
    elements.forEach(element => {
        element.classList.remove('cursor-not-allowed');
        element.disabled = false;
    });
}

function copyFallback(text) {
    const textarea = document.createElement("textarea");
    textarea.value = text;
    textarea.style.position = "fixed";
    textarea.style.opacity = "0";
    document.body.appendChild(textarea);
    textarea.select();
    document.execCommand("copy");
    document.body.removeChild(textarea);
}

function isVideoPlaying(video) {
    return (
        video &&
        !video.paused &&
        !video.ended &&
        video.readyState > 2
    );
}

function importAppid(thiz,appId) {
    thiz.parentElement.classList.add("animate-pulse")
    thiz.classList.add("cursor-not-allowed")
    thiz.setAttribute('disabled',true)

    if (document.getElementById("leftAppsGuide") != null) {
        document.getElementById("leftAppsGuide").remove();
    }

    ipc.emit('importAppId', [NewCallBack(retVal => {
        thiz.parentElement.classList.remove("animate-pulse")
        thiz.classList.remove("cursor-not-allowed")
        thiz.removeAttribute('disabled')

        if (retVal.success) {
            importLeft(gameMap.get(appId), new Date().getTime(),false)
            thiz.classList.add('hidden')
        } else {
            console.log(retVal.reason)
            alertMsg(retVal.reason)
        }
    }), appId])
}

function buildHtmlImportLeft(gameInfo,dateInMs,isFileImport){
    let dataIn=formatDateTime(dateInMs)

    var divTextColor=""
    if (isFileImport) {
        divTextColor="text-red-500"
    }

    return `<div id="importedAppid-${gameInfo.id}" class="flex items-center space-x-2 relative rounded-xl inline-block group hover:bg-gray-600 hover:cursor-pointer"
                    onmouseover="this.lastElementChild.classList.remove('hidden');
                                ipc.emit('enableDRMOrOnline',[${gameInfo.id}],(result=>{if(result){this.children[this.children.length - 2].classList.remove('hidden')}}))"
                    onmouseleave="this.lastElementChild.classList.add('hidden');this.children[this.children.length - 2].classList.add('hidden')"
                    onclick="chooseLeftApp!=null?chooseLeftApp.classList.remove('bg-gray-500'):null;this.classList.add('bg-gray-500');
                            chooseLeftApp=this;changeBodyBg('`+gameInfo.background+`')">
                    <img  width="24"  height="24"  viewBox="0 0 24 24" fill="none" stroke="currentColor"
                          stroke-width="2" stroke-linecap="round" stroke-linejoin="round" class="w-6 h-6 rounded-lg"
                          onerror="this.onerror=null; this.src='`+gameInfo.imageHeader+`';"
                          src="`+gameInfo.imageIcon+`"/>
                    <a class="`+divTextColor+` block text-sm truncate ..." href="#" rel="ugc">
                        `+gameInfo.name+`
                    </a>
                     <div class="absolute left-8 -translate-y-3/4 hidden group-hover:block group-focus:block bg-gray-700 text-slate-200 text-sm rounded transition-opacity duration-300 opacity-0 group-hover:opacity-100 group-focus:opacity-100">
                      {{.ImportTime}}:`+dataIn+`
                    </div>
                    
                    <div onclick="ipc.emit('launchDRMOrOnline',[${gameInfo.id}]);" 
                        class="absolute animate-pulse hidden text-2xl text-gray-300 hover:bg-blue-600/75 right-8 flex items-center rounded-full hover:cursor-pointer z-10">
                        >
                    </div>
                    
                    <div onclick="ipc.emit('removeAppId',[${gameInfo.id}]);this.parentElement.remove();userImportAppIds.delete(${gameInfo.id})" 
                        class="absolute hidden text-2xl text-gray-300 hover:bg-red-600/75 right-0 flex items-center rounded-full hover:cursor-pointer z-10">
                        ×
                    </div>
                </div>`;
}

function importLeft(gameInfo,dateInMs,isFileImport){
    let appId=gameInfo.id;
    if (userImportAppIds.has(appId)) {
        return
    }
    userImportAppIds.add(appId)

    document.getElementById("leftApps").insertAdjacentHTML('afterbegin', buildHtmlImportLeft(gameInfo,dateInMs,isFileImport))
}

function gameCategoryChange(searchWords){
    userImportAppIds.forEach(function (gameId) {
        let gameInfo= gameMap.get(gameId);
        let isHidden=true;
        if (searchWords === 'auth1') {
            if (gameInfo.auth===1){
                isHidden=false;
            }
        }else if (searchWords === 'auth2') {
            if (gameInfo.auth===2){
                isHidden=false;            }
        }else{
            if ((gameId+"").includes(searchWords)) {
                isHidden=false;
            }else if (gameInfo.name!=null&&gameInfo.name.toLowerCase().includes(searchWords.toLowerCase())){
                isHidden=false;
            }else{
                let hadAdded=false;
                if (gameInfo.genres != null) {
                    for (let i in gameInfo.genres) {
                        if (gameInfo.genres[i].toLowerCase().includes(searchWords.toLowerCase())){
                            isHidden=false;
                            hadAdded=true
                            break
                        }
                    }
                }
                if (!hadAdded&&gameInfo.categories != null) {
                    for (let i in gameInfo.categories) {
                        if (gameInfo.categories[i].toLowerCase().includes(searchWords.toLowerCase())){
                            isHidden=false;
                            hadAdded=true
                            break
                        }
                    }
                }
            }
        }
        let importedAppElm = document.getElementById("importedAppid-"+gameId);
        if (isHidden) {
            if (!importedAppElm.classList.contains('hidden')) {
                importedAppElm.classList.add('hidden')
            }
        }else{
            importedAppElm.classList.remove('hidden')
        }
    })

}

function changeBodyBg(background){
    let likeBodyElm = document.body.firstElementChild;

    const img = new Image();
    img.src = background;
    img.onload = () => {
        likeBodyElm.style.backgroundImage = `url(${img.src})`;
    };
}

function initMyImportGame(){
    ipc.emit('getMyImportGameInfos',function (result) {
        result=eval(result)
        if (document.getElementById("leftAppsTmp")) {
            document.getElementById("leftAppsTmp").remove()
        }

        if (result==null||result.length === 0) {
            document.getElementById("leftAppsGuide").classList.remove('hidden');
            return
        }
        userImportAppIds.clear()

        let leftAppsHtml="";
        result.forEach(function (myImportGameInfo) {
            userImportAppIds.add(myImportGameInfo.appInfo.id)
            leftAppsHtml= buildHtmlImportLeft(myImportGameInfo.appInfo,myImportGameInfo.dateIn,myImportGameInfo.isFileImport)+leftAppsHtml
        })
        document.getElementById("leftApps").innerHTML=leftAppsHtml;

        if(result[0].appInfo.name=="net error,wait and auto retrying"){
            setTimeout(function() {
                initMyImportGame()
            }, 500);
        }
    })
}

function alertMsg(message,time) {
    let notification = document.getElementById('notification');
    if (notification) {
        notification.firstElementChild.textContent=message;

        // Show notification
        notification.classList.remove('-translate-y-full');
        notification.classList.add('bg-red-500');

        // Hide notification after 3 seconds
        if (time == undefined || time == null) {
            time=3000
        }
        setTimeout(function() {
            notification.classList.remove('bg-red-500');
            notification.classList.add('-translate-y-full');
        }, time); // Hide after 5 seconds (2s delay + 3s display)
    }
}

function showMsg(message,time) {
    let notification = document.getElementById('notification');
    if (notification) {
        notification.firstElementChild.textContent=message;

        // Show notification
        notification.classList.remove('-translate-y-full');
        notification.classList.add('bg-green-500');
        // Hide notification after 3 seconds
        if (time == undefined || time == null) {
            time=3000
        }
        // Hide notification after 3 seconds
        setTimeout(function() {
            notification.classList.remove('bg-green-500');
            notification.classList.add('-translate-y-full');
        }, time); // Hide after 5 seconds (2s delay + 3s display)
    }
}

function formatDateTime(timeInMs) {
    const date = new Date(timeInMs);
    const year = date.getFullYear();
    const month = (date.getMonth() + 1).toString().padStart(2, '0');
    const day = date.getDate().toString().padStart(2, '0');
    // const hours = date.getHours().toString().padStart(2, '0');
    // const minutes = date.getMinutes().toString().padStart(2, '0');
    // const seconds = date.getSeconds().toString().padStart(2, '0');
    // return `${year}-${month}-${day} ${hours}:${minutes}:${seconds}`;
    return `${year}-${month}-${day}`;
}

ipc.on('kitNetOK',()=>{
    //maybe call early
    try {
        initMyImportGame()
        ipc.emit('flushApplicationStatus');
    }catch (e){
        console.log(e.message)
    }
});

ipc.on('newSysAd',(userSysAd)=>{
    try {
        initGameTop(userSysAd);
        redNotice(userSysAd);
    }catch (e){
        console.log(e.message)
    }
});

ipc.on('windowShowAndChoose',()=>{
    try {
        setTimeout(function() {
            reRenderGameListHeight();
        }, 50);
    }catch (e){
        console.log(e.message)
    }
});

ipc.on('applicationStatusUpdate',(applicationStatusJson)=>{
    try {
        console.log(applicationStatusJson)
        applicationStatus = applicationStatusJson

        let applicationStatusElm = document.getElementById("applicationStatus");
        let applicationStatusSvg = document.getElementById("applicationStatusSvg");


        applicationStatusElm.removeAttribute("onClick")
        applicationStatusElm.classList.remove('hover:cursor-pointer')

        let messageArray = ["{{.Please_Restart_Steam}}",
            "{{.Waiting_Steam_Active}}",
            "{{.Error_Steam_Active}}",
            "{{.Success_Steam_Active}}",
            "{{.Initing_Steam_Env}}"]
        let svgArray = [`<svg class="icon" viewBox="0 0 1024 1024" width="24" height="24" xmlns="http://www.w3.org/2000/svg"><path d="M821.248 422.912h-2.048c-14.848 0-28.672 3.072-42.496 10.24-15.872-35.84-49.664-58.368-88.064-58.368-15.36 0-30.72 3.584-44.544 10.24-15.872-35.84-49.664-58.368-88.064-58.368-12.288 0-24.064 2.048-35.328 6.144V253.952c0-55.808-42.496-99.328-96.768-99.328-55.296 0-99.84 44.544-99.84 99.328v333.824l-41.984-41.472c-39.936-39.424-108.544-32.768-141.312 0-31.744 31.744-55.296 98.816-6.656 146.944l256 254.464c5.12 5.12 11.264 10.24 18.432 14.336 46.08 37.376 100.864 61.952 218.112 61.952 268.288 0 290.304-151.04 290.304-319.488V522.24c0.512-55.296-41.984-99.328-95.744-99.328zM243.712 598.528l91.648 91.136c19.968 19.968 53.76 5.632 53.76-22.528V263.68c0-19.456 15.872-34.816 35.328-34.816 18.432 0 32.256 14.848 32.256 34.816v296.96c0 17.92 14.336 32.256 32.256 32.256 16.896 0 30.208-12.8 32.256-28.672v-128c0-19.968 14.336-34.816 33.28-34.816 0.512 0 15.36 0 25.088 9.728 6.144 5.632 8.704 14.336 8.704 25.088V599.04c0 17.92 14.336 32.256 32.256 32.256 16.896 0 30.208-12.8 32.256-28.672V484.352c0-19.968 14.336-34.816 32.256-34.816 34.816 2.56 35.84 31.744 35.84 34.816v143.36c0 17.92 14.336 32.256 32.256 32.256 16.896 0 29.696-12.288 31.744-28.672v-102.912c0-19.456 14.848-34.816 33.792-34.816 0 0 14.848-0.512 24.576 9.216 6.144 5.632 9.216 14.336 9.216 26.112v176.128c0 142.848 0 255.488-225.792 255.488-93.184 0-152.064-19.456-197.632-64.512l-242.176-240.64c-8.192-8.192-12.288-17.92-11.264-28.16 0.512-9.216 5.12-18.944 12.8-26.624s18.432-11.264 28.672-11.264c10.24-1.024 19.968 2.56 26.624 9.216z" fill="#040000"></path><path d="M219.648 274.944c17.408-2.56 30.208-17.92 30.208-35.84 0.512-92.672 75.776-168.448 168.96-168.448s168.448 75.264 168.96 168.448c0 17.408 12.8 33.28 30.208 35.84 22.016 3.072 40.448-13.824 40.448-34.816C658.432 107.52 550.912 0 418.816 0S179.2 107.52 179.2 239.616c0 21.504 18.432 38.4 40.448 35.328z" fill="#040000"></path></svg>`,
            `<svg class="icon" viewBox="0 0 1024 1024" width="24" height="24" xmlns="http://www.w3.org/2000/svg"><path d="M512 512m-512 0a512 512 0 1 0 1024 0 512 512 0 1 0-1024 0Z" fill="#007046"></path><path d="M512 227.555556a284.444444 284.444444 0 1 1 0 568.888888A284.444444 284.444444 0 0 1 512 227.555556z m0 68.266666a216.177778 216.177778 0 1 0 0 432.355556 216.177778 216.177778 0 0 0 0-432.355556z" fill="#DFFFFF" p-id="25472"></path><path d="M512.341333 426.666667a28.444444 28.444444 0 0 1 27.989334 23.324444l0.455111 5.12v76.8l47.274666 44.771556a28.444444 28.444444 0 0 1 4.323556 36.181333l-3.185778 3.982222a28.444444 28.444444 0 0 1-36.181333 4.323556l-4.039111-3.185778-56.149334-53.134222a28.444444 28.444444 0 0 1-8.533333-16.042667l-0.398222-4.608V455.111111a28.444444 28.444444 0 0 1 28.444444-28.444444z" fill="#DFFFFF" p-id="25473"></path></svg>`,
            `<svg class="icon" viewBox="0 0 1024 1024" width="24" height="24" xmlns="http://www.w3.org/2000/svg"><path d="M512 512m-512 0a512 512 0 1 0 1024 0 512 512 0 1 0-1024 0Z" fill="#FF9F7F"></path><path d="M565.536 678.4c12.0384 0 21.4784 11.456 21.0944 25.6l-3.6992 134.4c-0.3904 14.144-9.856 25.6-21.1392 25.6H449.408c-11.2832 0-20.7488-11.456-21.1392-25.6l-3.6992-134.4c-0.384-14.144 9.056-25.6 21.0944-25.6h119.872zM576 160a24.768 24.768 0 0 1 24.896 25.6l-11.0976 403.2c-0.384 14.144-10.6752 25.6-22.9696 25.6H444.3712c-12.2944 0-22.5792-11.456-22.976-25.6L410.304 185.6A24.768 24.768 0 0 1 435.2 160h140.8z" fill="#DFFFFF" p-id="6840"></path></svg>`,
            `<svg class="icon" viewBox="0 0 1024 1024" width="24" height="24" xmlns="http://www.w3.org/2000/svg"><path d="M512 0c285.257143 0 512 226.742857 512 512s-226.742857 512-512 512-512-226.742857-512-512 226.742857-512 512-512z m270.628571 292.571429l-365.714285 365.714285-160.914286-160.914285-51.2 51.2 204.8 204.8 416.914286-416.914286-43.885715-43.885714z" fill="#46A21A" p-id="7976"></path></svg>`,
            `<svg class="icon" viewBox="0 0 1024 1024" width="24" height="24" xmlns="http://www.w3.org/2000/svg"><path d="M985.344 524.8a477.952 477.952 0 0 1-14.08 101.568 472.768 472.768 0 0 1-341.44 345.6l-2.176 0.576a478.72 478.72 0 0 1-519.872-201.152l-67.072 38.848 27.136-244.224 235.072 91.584-65.92 38.464 5.248 7.36A328.512 328.512 0 0 0 835.968 524.8h149.44zM507.712 32a477.504 477.504 0 0 1 404.032 222.528l69.312-40.192-38.656 247.68-229.248-93.44 68.992-39.36-4.096-6.144a328.576 328.576 0 0 0-598.528 171.84H28.48c-1.152-4.224 1.472-36.8 1.984-41.856A473.024 473.024 0 0 1 479.488 32.832C488.832 32.192 498.24 32 507.776 32z" p-id="5851" fill="#DFFFFF"></path></svg>`]

        let index = 4;
        if (applicationStatusJson.steamConnect == true) {
            index = 3;
        } else {
            if (applicationStatusJson.steamInject == 0) {
                if (applicationStatusJson.steamEnv == false) {
                    index = 4;
                } else {
                    index = 0;
                    //ipc.emit('checkAntivirus',(isCheck=>{
                    //    if(!isCheck){
                    applicationStatusElm.setAttribute('onClick', "ipc.emit('openUrl',['steam://'])")
                    applicationStatusElm.classList.add('hover:cursor-pointer')
                    //   }
                    //}));

                }
            } else if (applicationStatusJson.steamInject == 1) {
                index = 1;
            } else if (applicationStatusJson.steamInject == 2) {
                index = 2
            }
        }

        if (applicationStatusJson.steamConnect == true && (1 != applicationStatusJson.steamInject)) {
            applicationStatusElm.classList.add("line-through")
        } else {
            applicationStatusElm.classList.remove("line-through")
        }

        for (let i = 0; i < applicationStatusSvg.childElementCount; i++) {
            if (i == index) {
                applicationStatusSvg.children.item(i).classList.remove('hidden')
            }else{
                applicationStatusSvg.children.item(i).classList.add('hidden')
            }
        }
        applicationStatusElm.lastElementChild.textContent = messageArray[index];


        if (index == 4) {
            applicationStatusSvg.classList.add("animate-spin")
        } else {
            applicationStatusSvg.classList.remove("animate-spin")
        }


        applicationStatusElm.classList.add("animate-bounce")

        setTimeout(function () {
            applicationStatusElm.classList.remove('animate-bounce');
        }, index == 0 ? 2000 : 1000);

        if (applicationStatusJson.guiUpdate || applicationStatusJson.kitUpdate) {
            setTimeout(function () {
                showMsg("{{.New_Version}}, {{.Need_to_restart_the_application_to_be_available}}", 3333)
                updateVersionNotice();
            }, 5555);
        }
    }catch (e){
        console.log(e.message)
    }
});



(function() {
    try {
        setTimeout(function() {
            document.getElementById('slogan').classList.remove('animate-ping')
            document.getElementById('appIco').classList.remove('animate-spin')
        }, 1000);

        initMyImportGame()

        ipc.emit('flushApplicationStatus');

        document.getElementById('itemGame').click()

        initSpeedAppList(false)

    }catch (e){
        alertMsg("{{.Resource_loading_error_If_it_affects_usage_you_can_click_Refresh_on_the_taskbar}}",2000);
        console.log(e.message)
    }
})();