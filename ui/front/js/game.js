let gameMap = new Map();

let gameTopCurrentIndex = 0;
const gameTopCarousel = document.getElementById('gameTop').children[2];
const gameTopPrevButton = document.getElementById('gameTopPrevButton');
const gameTopNextButton = document.getElementById('gameTopNextButton');
let isTrunOnVideoSound=false;

document.getElementById('itemGame').addEventListener('click',initGame)

function initGame(){
    ipc.emit('isTrunOnVideoSound',(retVal => {
        isTrunOnVideoSound=retVal;
    }))
    document.getElementById('itemGame').removeEventListener('click',initGame)

    setTimeout(() => {
        ipc.emit('getSysAd',(retVal => {
            initGameTop(retVal);
            redNotice(retVal);
        }))
        initGameList();
        initSearchGame();
    })

    gameTopPrevButton.addEventListener('click', () => {
        if (gameTopCurrentIndex > 0) {
            gameTopCurrentIndex--;
            updateCarousel();
        }
    });

    gameTopNextButton.addEventListener('click', () => {
        if (gameTopCurrentIndex < (gameTopCarousel.children.length - 4)) {
            gameTopCurrentIndex++;
            updateCarousel();
        }

    });

    let toRight=true
    setInterval(function (){
        if (focusApp) {
            if (toRight) {
                if(gameTopCurrentIndex < gameTopCarousel.children.length - 4){
                    gameTopNextButton.click()
                }else{
                    toRight=false
                }
            }else{
                if(gameTopCurrentIndex >0){
                    gameTopPrevButton.click()
                }else{
                    toRight=true
                }
            }
        }
    },8888)

    function updateCarousel() {
        const offset = -gameTopCurrentIndex * (100 / 4);
        gameTopCarousel.style.transform = `translateX(${offset}%)`;

        if(gameTopCurrentIndex == 0){
            gameTopPrevButton.classList.add('cursor-not-allowed')
        }else{
            gameTopPrevButton.classList.remove('cursor-not-allowed')
        }

        if(gameTopCurrentIndex == gameTopCarousel.children.length - 4){
            gameTopNextButton.classList.add('cursor-not-allowed')
        }else{
            gameTopNextButton.classList.remove('cursor-not-allowed')
        }
    }
}

function initGameTop(userSysAd){
    console.log(userSysAd);
    if(userSysAd==undefined||userSysAd==null||userSysAd.ads==undefined||userSysAd.ads==null||userSysAd.ads.length==0){
        return
    }

    let gameTopButton = document.getElementById('gameTopButton');
    let gameTop = document.getElementById('gameTop');

    gameTop.classList.remove('hidden');
    gameTopButton.classList.remove('hidden');

    gameTop.children[2].innerHTML = '';

    userSysAd.ads.forEach(function (ad) {
        gameTop.children[2].insertAdjacentHTML('beforeend', `<div class="min-w-[24%] rounded-lg border-2 border-neutral-700 border-dotted bg-card text-card-foreground shadow-sm col-span-1" data-v0-t="card">
                <div class="p-1  hover:cursor-pointer" onclick="ipc.emit('`+ad.targetType+`',['`+ad.targetUrl+`'])">
                    <img
                            src="`+ad.imgs[0]+`"
                            alt="`+ad.note+`"
                            loading="lazy"
                            class="w-full h-auto max-h-28 object-cover rounded-lg"
                    />
                    <p class="text-xs text-muted-foreground">`+ad.note+`</p>
                </div>
            </div>`);
    })

    if(gameTopCurrentIndex == 0){
        gameTopPrevButton.classList.add('cursor-not-allowed')
    }
    if(gameTopCarousel.children.length <= 3){
        gameTopNextButton.classList.add('cursor-not-allowed')
    }
}

function initSearchGame(){
    try {
        let searchGameInput = document.getElementById('searchGameInput');
        let searchGameButton = document.getElementById('searchGameButton');
        let gameSearchList = document.getElementById('gameSearchList');
        let searchGameClearButton = document.getElementById('searchGameClearButton');
        let gameSearchListDefaultHtml=gameSearchList.innerHTML;
        let gameTotal = document.getElementById('gameTotal');
        let gameList = document.getElementById('gameList')

        searchGameInput.addEventListener('keypress',function (event){
            if (event.key === 'Enter') {
                searchGameButton.click();
            }
        })

        searchGameInput.addEventListener('input',function (){
            if (searchGameInput.value.trim() == ""){
                searchGameClearButton.classList.add('hidden')
            }else{
                searchGameClearButton.classList.remove('hidden')
            }
        })

        searchGameClearButton.addEventListener('click',function (){
            document.getElementById('searchGameInput').value=''
            searchGameClearButton.classList.add('hidden')
            gameList.classList.remove('hidden')
            gameSearchList.innerHTML='';
            gameSearchList.style.height='0px';

            gameTotal.children[2].textContent=' '+gameMap.size+' '
            document.getElementById('gameListFlush').classList.remove('hidden')
        })

        searchGameButton.addEventListener('click',function () {
            if (searchGameInput.value.trim() == "") {
                gameList.classList.remove('hidden')
                gameTotal.children[2].textContent=' '+gameMap.size+' '
                document.getElementById('gameListFlush').classList.remove('hidden')

                gameSearchList.innerHTML = '';
                gameSearchList.style.height='0px';

                return
            }
            document.getElementById('gameList').classList.add('hidden')
            gameSearchList.classList.remove('hidden')

            //gameSearchList.classList.add("animate-pulse")
            gameSearchList.innerHTML = gameSearchListDefaultHtml;

            let result = searchGame(searchGameInput.value);

            //gameSearchList.classList.remove("animate-pulse")
            gameSearchList.innerHTML = '';

            gameTotal.children[2].textContent=' '+result.length+' '

            if (result.length==0) {
                gameSearchList.innerHTML = `
                <div class="flex flex-col mt-12 center items-center relative">
                    <div class="text-rose-700 text-5xl flex">{{.Nothing}}
                    <svg class="icon" viewBox="0 0 1024 1024" xmlns="http://www.w3.org/2000/svg" width="64" height="64"><path d="M511.99751 0C229.230546 0 0 229.230546 0 511.99751c0 282.770717 229.230546 512.002515 511.99751 512.002515 282.770717 0 512.002515-229.230546 512.002515-512.002515C1023.998774 229.230546 794.768228 0 511.99751 0L511.99751 0zM861.003813 861.003813c-45.33469 45.33469-98.11799 80.926387-156.891204 105.78553-60.836156 25.728606-125.474181 38.77681-192.115099 38.77681-66.637165 0-131.27519-13.048204-192.111346-38.77681-58.773214-24.859143-111.556514-60.449589-156.891204-105.78553C117.660271 815.669123 82.069825 762.887074 57.209431 704.11261c-25.728606-60.836156-38.77681-125.474181-38.77681-192.115099 0-66.637165 13.048204-131.27519 38.77681-192.111346 24.860394-58.773214 60.45084-111.556514 105.78553-156.891204 45.33469-45.33469 98.11799-80.926387 156.891204-105.78553 60.836156-25.728606 125.474181-38.77681 192.111346-38.77681 66.642169 0 131.280194 13.048204 192.115099 38.77681 58.773214 24.859143 111.556514 60.45084 156.891204 105.78553 45.33469 45.33469 80.926387 98.11799 105.78553 156.891204 25.728606 60.836156 38.77681 125.474181 38.77681 192.111346 0 66.642169-13.048204 131.280194-38.77681 192.115099C941.9302 762.887074 906.339754 815.669123 861.003813 861.003813L861.003813 861.003813zM423.516176 382.740226 122.469216 382.740226c-4.618789 0-8.36186 3.743071-8.36186 8.36186 0 4.617538 3.743071 8.365613 8.36186 8.365613l301.04696 0c4.618789 0 8.366864-3.743071 8.366864-8.365613C431.88304 386.483297 428.134965 382.740226 423.516176 382.740226L423.516176 382.740226zM423.516176 533.264957 122.469216 533.264957c-4.618789 0-8.36186 3.743071-8.36186 8.36186 0 4.622542 3.743071 8.366864 8.36186 8.366864l301.04696 0c4.618789 0 8.366864-3.743071 8.366864-8.366864C431.88304 537.008028 428.134965 533.264957 423.516176 533.264957L423.516176 533.264957zM301.218351 459.90853c0-15.589038-12.64162-28.221901-28.225655-28.221901-15.594042 0-28.221901 12.632863-28.221901 28.221901s12.627859 28.22065 28.221901 28.22065C288.57673 488.12918 301.218351 475.497568 301.218351 459.90853L301.218351 459.90853zM356.821464 322.81857c5.702178 1.42617 11.102858 2.135502 16.199539 2.135502 10.295946 0 19.327105-2.902381 26.979632-8.688377 21.644005-16.375934 22.90504-49.865907 22.943822-51.28332 0.141366-4.617538-3.484108-8.468197-8.097893-8.609563-4.514954-0.073811-8.478205 3.489112-8.614567 8.10665-0.010008 0.263967-1.237265 27.033427-16.32214 38.444037-7.305993 5.527034-16.820048 6.715509-29.027562 3.670511-4.521209-1.123422-9.026154 1.602565-10.145823 6.083741C349.618055 317.153923 352.340288 321.698901 356.821464 322.81857L356.821464 322.81857zM901.530809 382.740226 600.482598 382.740226c-4.617538 0-8.366864 3.743071-8.366864 8.36186 0 4.617538 3.748075 8.365613 8.366864 8.365613l301.048211 0c4.617538 0 8.36186-3.743071 8.36186-8.365613C909.891418 386.483297 906.148347 382.740226 901.530809 382.740226L901.530809 382.740226zM1013.820424 256.479149c4.617538 0 8.36186-3.743071 8.36186-8.360609L1022.182284 8.50823c0-4.618789-3.738066-8.36186-8.36186-8.36186-4.617538 0-8.36186 3.743071-8.36186 8.36186l0 239.610311C1005.458565 252.736079 1009.201635 256.479149 1013.820424 256.479149L1013.820424 256.479149zM952.040994 164.323551c4.617538 0 8.36186-3.748075 8.36186-8.365613L960.402854 8.50823c0-4.618789-3.743071-8.36186-8.36186-8.36186-4.622542 0-8.366864 3.743071-8.366864 8.36186l0 147.449708C943.679135 160.575476 947.418452 164.323551 952.040994 164.323551L952.040994 164.323551zM887.705718 93.152667c4.617538 0 8.366864-3.743071 8.366864-8.36186L896.072581 9.02115c0-4.618789-3.743071-8.36186-8.366864-8.36186-4.617538 0-8.36186 3.743071-8.36186 8.36186l0 75.769657C879.343858 89.409596 883.08818 93.152667 887.705718 93.152667L887.705718 93.152667zM901.530809 533.264957 600.482598 533.264957c-4.617538 0-8.366864 3.743071-8.366864 8.36186 0 4.622542 3.748075 8.366864 8.366864 8.366864l301.048211 0c4.617538 0 8.36186-3.743071 8.36186-8.366864C909.891418 537.008028 906.148347 533.264957 901.530809 533.264957L901.530809 533.264957zM779.227979 459.90853c0-15.584034-12.627859-28.221901-28.221901-28.221901-15.584034 0-28.226906 12.637867-28.226906 28.221901 0 15.589038 12.64162 28.22065 28.226906 28.22065C766.60012 488.12918 779.227979 475.497568 779.227979 459.90853L779.227979 459.90853zM623.998139 316.269448c7.652528 5.785996 16.683686 8.689628 26.979632 8.689628 5.091677 0 10.502365-0.714336 16.199539-2.140506 4.481176-1.119669 7.203409-5.659643 6.083741-10.135815-1.119669-4.481176-5.654639-7.222175-10.144572-6.083741-12.187498 3.044998-21.687791 1.866531-28.983776-3.635482-15.261269-11.494429-16.355917-38.230112-16.365926-38.499082-0.14637-4.612534-4.148403-8.248016-8.615818-8.087885-4.613785 0.142617-8.239259 3.993276-8.097893 8.610814C601.093099 266.404792 602.354133 299.889761 623.998139 316.269448L623.998139 316.269448zM571.690229 699.641442c-15.48145 1.017084-24.082256-4.773916-40.883538-16.116971-7.334767-4.950311-15.647836-10.55616-26.374136-16.83506-19.890067-11.645803-36.802691-11.323039-48.013137 0.015012-14.12784 14.304234-14.210407 41.147505-14.171626 44.162478l0.04879 0.776887c4.422378 41.753002 66.489544 56.911687 107.134136 56.911687 2.853591 0 5.61961-0.078815 8.249267-0.230189 34.774777-1.984128 46.580712-21.213652 46.131593-37.081669C603.287399 713.123752 588.651643 698.472983 571.690229 699.641442L571.690229 699.641442zM556.721699 751.627838c-34.213066 1.984128-94.042146-10.941476-97.756443-41.366434 0-6.221354 1.661363-24.023457 9.353923-31.80359 5.942375-6.021189 14.992299-4.755151 27.663944 2.668439 10.262168 6.011181 18.340045 11.454396 25.460887 16.263341 17.744557 11.967317 30.053404 20.35795 51.360883 18.936785l0.733101-0.025021c6.983229 0 13.317175 7.208413 13.551116 15.417648C587.415629 743.08458 576.063816 750.523182 556.721699 751.627838L556.721699 751.627838zM556.721699 751.627838" fill="#bfbfbf"></path></svg>
                    </div>
                     <div class="text-rose-700 mt-4 flex flex-1 text-xl">
                           {{.Use_appid_to_search_accurately_or_refresh_the_game_list_and_wait_for_the_game_name_to_load_refresh_button_on_the_right_side_of_the_search_box}}
                    </div>
                      <div class="text-red-700 mt-4 font-bold flex flex-1 text-xl">
                           {{.More_hidden_games_can_be_switched_by_clicking_on_the_settings}}
                    </div>
                    
                    <div class="mt-4 flex flex-1 text-xl">
                           {{.If_you_want_to_add_other_games_please_link_with}}: 
                    </div>
                    <div>
                        <div class="hover:scale-125 flex">
                           <svg class="icon flex pt-2 ml-1" viewBox="0 0 1327 1024"  xmlns="http://www.w3.org/2000/svg" width="24" height="24"><path d="M43.060245 31.973878a11.776 11.776 0 0 1-1.891265 1.619591C15.986939 56.351347 0 89.129796 0 125.701224v610.878694c0 74.501224 60.395102 134.896327 134.86498 134.896327h637.241469a33.290449 33.290449 0 0 0 33.311347-33.311347 33.290449 33.290449 0 0 0-33.311347-33.332245H134.86498c-37.637224 0-68.513959-30.605061-68.51396-68.524408V125.701224c0-6.238041 1.358367-12.193959 2.97796-17.878204l471.499755 409.6a33.196408 33.196408 0 0 0 21.660734 8.118858c7.585959 0 15.443592-2.706286 21.671184-8.118858L1059.986286 104.280816c2.716735 6.781388 4.336327 13.824 4.336326 21.40996v237.578448a33.290449 33.290449 0 0 0 33.311347 33.321796 33.290449 33.290449 0 0 0 33.311347-33.332244V125.701224c0-68.545306-55.797551-124.342857-124.301061-124.342857H124.31151C93.163102 1.358367 64.72098 12.998531 43.049796 31.973878z m519.700898 416.360489L124.31151 67.719837h876.638041L562.761143 448.334367z m763.715918 508.478694a65.306122 65.306122 0 0 1-65.264326 65.295674H933.511837a65.306122 65.306122 0 0 1-65.274776-65.295674v-190.171428c0-35.484735 28.713796-64.470204 64.188082-65.013551v-68.806531c0-91.021061 73.93698-164.978939 164.926694-164.978939 91.000163 0 164.937143 73.957878 164.937143 164.978939v68.806531c35.474286 0.543347 64.177633 29.528816 64.177632 65.013551v190.171428z m-228.832653-422.59853c-54.439184 0-98.857796 44.157388-98.586122 98.60702v68.806531h197.151347v-68.806531c0-54.449633-44.13649-98.60702-98.575674-98.60702z m162.481633 421.511836V768H934.870204v187.736816h325.255837z" fill="#20A0FF" p-id="26667"></path></svg>
                           <span onClick="ipc.emit('openUrl',['mailto://LuckyGameTools@gmail.com'])"
                            class="w-auto font-bold transition ease-in-out duration-700 select-all rounded-full shadow-2xl shadow-emerald-300
                            font-mono font-bold text-transparent bg-clip-text bg-gradient-to-br from-green-300 via-emerald-300 to-cyan-400">LuckyGameTools@Gmail.com</span> 
                       </div> 
                       <div class="hover:scale-125 flex">
                           <svg class="icon flex pt-1" viewBox="0 0 1024 1024"  xmlns="http://www.w3.org/2000/svg" width="24" height="24"><path d="M679.424 746.862l84.005-395.996c7.424-34.852-12.581-48.567-35.438-40.009L234.277 501.138c-33.72 13.13-33.134 32-5.706 40.558l126.282 39.424 293.156-184.576c13.714-9.143 26.295-3.986 16.018 5.157L426.898 615.973l-9.143 130.304c13.13 0 18.871-5.706 25.71-12.581l61.696-59.429 128 94.282c23.442 13.129 40.01 6.29 46.3-21.724zM1024 512c0 282.843-229.157 512-512 512S0 794.843 0 512 229.157 0 512 0s512 229.157 512 512z" fill="#1296DB" p-id="4245"></path></svg>
                           <span  onClick="ipc.emit('openUrl',['https://t.me/luckygametools'])"
                            class="w-autofont-bold transition ease-in-out duration-700 select-all rounded-full shadow-2xl shadow-emerald-300
                            font-mono font-bold text-transparent bg-clip-text bg-gradient-to-br from-green-300 via-emerald-300 to-cyan-400">https://t.me/luckygametools</span> 
                       </div> 
                   </div>
                </div>
                `;
                reRenderGameListHeight();
            }else{
                gameTotal.children[2].textContent=' '+result.length+' '
                processGameList(result)
                initVirtualGameList(gameSearchList,result)
            }
            document.getElementById('gameListFlush').classList.add('hidden')
        })
    }catch (e){
        alertMsg("{{.Resource_loading_error_If_it_affects_usage_you_can_click_Refresh_on_the_taskbar}}",2000);
        console.error(e)
    }
}

function initGameList(){
    try {
        let gameList = document.getElementById("gameList");
        let gameListTmp =  document.getElementById("gameListTmp");
        const period=10;

        ipc.emit('getAllSteamSupportGameIds',function (resultAppIds) {
            if (resultAppIds == null) {
                if (applicationStatus.steamEnv==false) {
                    alertMsg("{{.Application_initialization_in_progress}},{{.Wait_a_moment}}🤞")
                    setTimeout(function() {
                        initGameList();
                    }, 8000);
                }else{
                    alertMsg("{{.Query_Game_List_Error}},{{.And_Auto_Retry_Again}}👊")
                    setTimeout(function() {
                        initGameList();
                    }, 5000);
                }

                return
            }else{
                function lazyGameList(appIds) {
                    let appidsArgReq;
                    let remainingSize = appIds.length;

                    if (remainingSize > period) {
                        appidsArgReq = appIds.slice(0, period)
                        appIds = appIds.slice(period)
                    } else {
                        appidsArgReq = appIds.slice(0, remainingSize)
                    }

                    setTimeout(function (){
                        var appidsArg = JSON.stringify(appidsArgReq);

                        ipc.emit('getSteamSupportGameInfos', [appidsArg], (result => {

                            try {
                                result = eval(result)
                                processGameList(result);
                                if (remainingSize > period) {
                                    lazyGameList(appIds)
                                } else {
                                    let searchGameInput = document.getElementById('searchGameInput');
                                    let searchGameButton = document.getElementById('searchGameButton');
                                    searchGameInput.removeAttribute('disabled')
                                    searchGameButton.removeAttribute('disabled')
                                    searchGameButton.classList.remove('cursor-not-allowed')
                                    searchGameInput.classList.remove('cursor-not-allowed')

                                    gameListTmp.classList.add('hidden')
                                    initVirtualGameList(gameList, Array.from(gameMap.values()))
                                }
                            } catch (e) {
                                console.error(e)
                                gameListTmp.classList.add('hidden')
                                if (gameMap != null && gameMap.values() != null) {
                                    initVirtualGameList(gameList, Array.from(gameMap.values()));
                                } else {
                                    initGameList();
                                }
                                alertMsg("{{.Resource_loading_error_If_it_affects_usage_you_can_click_Refresh_on_the_taskbar}}", 2000);
                            }
                        }));
                    },1)
                }

                var gameListFlush = document.getElementById('gameListFlush');
                gameListFlush.classList.remove('hidden')

                let gameTotal = document.getElementById('gameTotal');
                gameTotal.classList.remove('hidden');
                gameTotal.children[2].textContent=' '+resultAppIds.length+' '

                function flushGameListClick(){
                    gameListFlush.classList.add('animate-spin');
                    gameListFlush.classList.remove('hover:cursor-pointer');
                    gameListFlush.removeEventListener("click", flushGameListClick);

                    while (gameList.firstChild) {
                        gameList.removeChild(gameList.firstChild);
                    }
                    gameListTmp.classList.remove('hidden');
                    ipc.emit('getAllSteamSupportGameIds',function (supportAppIds) {
                        if (supportAppIds != null) {
                            gameMap=new Map();
                            gameTotal.children[2].textContent = ' ' + supportAppIds.length + ' ';
                            setTimeout(() => lazyGameList(supportAppIds),10)
                        }
                        setTimeout(function() {
                            gameListFlush.classList.remove('animate-spin');
                            gameListFlush.classList.add('hover:cursor-pointer');
                            gameListFlush.addEventListener('click',flushGameListClick)
                        }, 2222);
                    })
                }
                gameListFlush.addEventListener('click',flushGameListClick)

                setTimeout(() => lazyGameList(resultAppIds),10)
            }
        })
    }catch (e){
        alertMsg("{{.Resource_loading_error_If_it_affects_usage_you_can_click_Refresh_on_the_taskbar}}",2000);
        console.log(e.message)
    }
}

function searchGame(searchWords){
    let retArray = new Array();

    gameMap.forEach(function (gameInfo,gameId){
        if (searchWords === 'auth1') {
            if (gameInfo.auth===1){
                retArray.push(gameInfo)
            }
        }else if (searchWords === 'auth2') {
            if (gameInfo.auth===2){
                retArray.push(gameInfo)
            }
        }else{
            if ((gameId+"").includes(searchWords)) {
                retArray.push(gameInfo)
            }else if (gameInfo.name.toLowerCase().includes(searchWords.toLowerCase())){
                retArray.push(gameInfo)
            }else{
                let hadAdded=false;
                if (gameInfo.genres != null) {
                    for (let i in gameInfo.genres) {
                        if (gameInfo.genres[i].toLowerCase().includes(searchWords.toLowerCase())){
                            retArray.push(gameInfo)
                            hadAdded=true
                            break
                        }
                    }
                }

                if (!hadAdded&&gameInfo.categories != null) {
                    for (let i in gameInfo.categories) {
                        if (gameInfo.categories[i].toLowerCase().includes(searchWords.toLowerCase())){
                            retArray.push(gameInfo)
                            hadAdded=true
                            break
                        }
                    }
                }
            }
        }

    });
    return retArray
}

function processGameList(result){
    if (result == null) {
        return
    }
    result.forEach(function (gameInfo) {
        gameMap.set(gameInfo.id,gameInfo)
        //console.log(gameInfo.name)
        let tag=""
        let three=3

        if (gameInfo.genres != null) {
            for (let i in gameInfo.genres) {
                if (three-- > 0) {
                    tag+=`<div class="will-change-auto border border-dotted  border-emerald-300 rounded-md shrink w-fill px-1">`+gameInfo.genres[i]+`</div>`
                }else{
                    break
                }
            }
        }

        three+=3
        if (gameInfo.categories != null) {

            for (let i in gameInfo.categories) {
                if (three-- > 0) {
                    tag += `<div class="will-change-auto border border-dotted  border-emerald-300 rounded-md shrink w-fill px-2">` + gameInfo.categories[i] + `</div>`
                } else {
                    break
                }
            }
        }
        gameInfo.tag=tag;
        if (gameInfo.movies == null) {
            gameInfo.movies=["blank"]
        }
    })
}

/**
 * Virtual Rolling Grid Component
 * @param {HTMLElement} container - Container elements of grid
 * @param {String} spacerClassNames - Grid Spacer Container Style
 * @param {Array} data - The data array to be rendered
 * @param {Function} renderItem - A callback function for rendering a single item
 * @param {number} itemsPerRow - Number of items displayed per line
 * @param {number} estimatedRowHeight - Estimated height for each row (used for initialization)
 * @param {number} bufferRows - Buffer line count
 */
function VirtualScrollGrid({ container,spacerClassNames='will-change-auto grid grid-cols-5 gap-4 content-start', data, renderItem, itemsPerRow = 5, bufferRows = 10, estimatedRowHeight = 100 }) {
    const totalRows = Math.ceil(data.length / itemsPerRow);
    const rowHeights = Array(totalRows).fill(estimatedRowHeight);

    const spacer = document.createElement('div');
    spacer.className ="spacer "+spacerClassNames;

    let isRendering = false;
    let lastRenderedRange = [0, 0];
    const renderedRows = new Map();

    /**
     * Rendering rows within the visible range
     */
    function renderVisibleRows() {
        const scrollTop = container.scrollTop;
        // Calculate the visual range index corresponding to the current scrolling position
        let offsetTop = 0;
        let startIndex = 0;
        while (offsetTop < scrollTop && startIndex < totalRows) {
            offsetTop += rowHeights[startIndex];
            startIndex++;
        }
        // Adjust the start and end indexes based on the buffer
        startIndex = Math.max(0, startIndex - bufferRows / 2);
        const endIndex = Math.min(totalRows, startIndex + bufferRows);

        // If the range has not changed, skip rendering
        if (lastRenderedRange[0] === startIndex && lastRenderedRange[1] === endIndex) {
            return;
        }
        let isScrollDown=true;
        if (lastRenderedRange[0] > startIndex) {
            isScrollDown=false;
        }

        lastRenderedRange = [startIndex, endIndex];

        if (isScrollDown) {
            for (let rowIndex = startIndex; rowIndex < endIndex; rowIndex++) {
                if (!renderedRows.has(rowIndex)) {
                    let row = [];

                    for (let i = 0; i < itemsPerRow; i++) {
                        const itemIndex = rowIndex * itemsPerRow + i;
                        if (itemIndex >= data.length) break; // Prevent crossing boundaries

                        const item = renderItem(data[itemIndex], itemIndex);
                        spacer.appendChild(item);
                        row.push(item)
                    }
                    renderedRows.set(rowIndex, row); // Record rendered lines
                }
            }
        }

        var element = spacer.children.item(startIndex+(endIndex-startIndex)/2);
        if (element != null) {
            const measuredHeight=element.offsetHeight;
            rowHeights.fill(measuredHeight); // Update the height of all rows
        }else{
            console.log("waht",startIndex,endIndex)
        }

    }


    /**
     * Initialize the height of each row
     */
    function initializeRowHeights() {
        spacer.innerHTML='';
        // Create a temporary line to measure the actual height
        let item
        let itemIndex = 0;
        let measuredHeight = 0;

        for (let i = 0; i < bufferRows; i++) {
            for (let j = 0; j < itemsPerRow; j++) {
                if (itemIndex >= data.length) break;
                item = renderItem(data[itemIndex], itemIndex);
                spacer.appendChild(item);
                itemIndex++;
                if (measuredHeight < item.offsetHeight) {
                    measuredHeight=item.offsetHeight;
                }
            }
        }

        rowHeights.fill(measuredHeight); // Update the height of all rows
        spacer.innerHTML='';
        renderVisibleRows(); //Rendering initial content
    }


    /**
     * Rolling event handling (optimized through requestAnimationFrame)
     */
    function onScroll() {
        if (isRendering) return;
        isRendering = true;

        requestAnimationFrame(() => {
            renderVisibleRows();
            isRendering = false;
        });
    }

    container.appendChild(spacer);
    container.addEventListener('scroll', onScroll);

    initializeRowHeights();

}

function reRenderGameListHeight(){
    const gameSearchList=document.getElementById('gameSearchList')
    if(gameSearchList.style.height!=0) {
        gameSearchList.style.height=`calc(100vh - ${gameSearchList.getBoundingClientRect().y+5}px)`
    }
    const gameList=document.getElementById('gameList')
    if(gameList.style.height!=0) {
        gameList.style.height=`calc(100vh - ${gameList.getBoundingClientRect().y+5}px)`
    }
}

function initVirtualGameList(gridContainer,data){
    gridContainer.style.height=`calc(100vh - ${gridContainer.getBoundingClientRect().y+5}px)`
    // 渲染单个项
    function renderGridItem(gameInfo, index) {
        const item = document.createElement('div');
        item.innerHTML = `
                        <div class="`+(gameInfo.isDrm?"drm-tag :":"")+` relative  items-center group  rounded-lg border-2 border-neutral-700 border-dotted bg-card text-card-foreground shadow-sm col-span-1 hover:z-40" data-v0-t="card"
                           onmouseover="userImportAppIds.has(`+gameInfo.id+`)?null:this.lastElementChild.classList.remove('hidden')"
                           onmouseleave="this.lastElementChild.classList.add('hidden');this.children.item(1).children.item(1).classList.add('hidden');
                                         this.children.item(1).children.item(1).classList.add('z-20');this.children.item(1).setAttribute('playing','no');
                                         this.children.item(1).firstElementChild.firstElementChild.currentTime>0?this.children.item(1).firstElementChild.firstElementChild.setAttribute('data',this.children.item(1).firstElementChild.firstElementChild.currentTime):null;
                                         '${gameInfo.movies[0]}'!='blank'?this.children.item(1).firstElementChild.firstElementChild.load():'';this.children.item(1).firstElementChild.firstElementChild.currentTime=0;">
                            <div class="will-change-transform absolute left-1/2 transform -translate-x-1/2  -translate-y-full mt-4 hidden group-hover:block group-focus:block bg-gray-700 
                                        text-slate-200 text-sm rounded py-0 px-3 transition-opacity duration-300 opacity-0 group-hover:opacity-100 group-focus:opacity-100  z-50">
                             `+(gameInfo.isDrm?"DRM:":"")+gameInfo.id+`
                            </div>
                            <div class="pb-2" style="position: relative;" playing="no" >
                                <div style="width: 100%; height: auto; padding-bottom: 50%; position: relative;">
                                    <video  poster="${gameInfo.imageHeader}"
                                            src="`+gameInfo.movies[0]+`"
                                            alt="`+escapeHtml(gameInfo.name)+`"
                                            data="10"
                                            preload="none"
                                            class="will-change-auto absolute w-full h-auto rounded-lg transition ease-in-out delay-75 duration-700 hover:cursor-pointer z-10"
                                            loop="loop" onmouseover="if('${gameInfo.movies[0]}'!=='blank'){this.muted=!isTrunOnVideoSound;this.currentTime=this.getAttribute('data');if(this.parentElement.parentElement.getAttribute('playing')!=='yes'){this.parentElement.nextElementSibling.classList.remove('hidden')}}" 
                                            onclick="if('${gameInfo.movies[0]}'!=='blank'){this.pause();this.currentTime=this.currentTime+5;this.play();this.parentElement.nextElementSibling.classList.add('hidden');this.parentElement.setAttribute('playing','yes')}"
                                    />
                                </div>
                                <div class="hidden absolute text-6xl  top-1/3 left-1/2 transform -translate-x-1/2 -translate-y-1/2 z-20"
                                        onclick="this.parentElement.setAttribute('playing','yes');this.previousElementSibling.firstElementChild.play();this.classList.remove('z-20')">
                                    <svg viewBox="0 0 1024 1024" width="48" height="48"><path d="M512 960C264.576 960 64 759.424 64 512S264.576 64 512 64s448 200.576 448 448-200.576 448-448 448z m0-64c212.077 0 384-171.923 384-384S724.077 128 512 128 128 299.923 128 512s171.923 384 384 384z m134.51-329.505L442.78 691.96c-15.048 9.267-34.76 4.58-44.028-10.468a32 32 0 0 1-4.752-16.78V359.288c0-17.673 14.327-32 32-32a32 32 0 0 1 16.78 4.752l203.73 125.465c30.097 18.535 39.47 57.958 20.935 88.055a64 64 0 0 1-20.935 20.935z" fill="#D8D8D8"></path></svg>
                                </div>
                                <h3 class="mb-2 text-sm truncate ...">`+escapeHtml(gameInfo.name)+`</h3>
                                <div class="flex flex-1 absolute z-0 bottom-0 w-full gap-3 text-xs text-muted-foreground truncate ...">`+ gameInfo.tag+`</div>
                            </div>
                            <button class="will-change-auto absolute left-1/2 transform -translate-x-1/2 bottom-0 h-1/5 opacity-75 flex
                                            bg-emerald-600 shadow-lg shadow-emerald-700/50 text-2xl font-bold text-center
                                            hidden border-1 border-double ring-2 ring-offset-2 ring-offset-emerald-500 rounded-lg z-20"
                                            onclick="importAppid(this,`+gameInfo.id+`)"">
                                <svg class="will-change-auto icon min-w-6 h-full"  viewBox="0 0 1024 1024" xmlns="http://www.w3.org/2000/svg"><path d="M514 114.3c219.9 0 398.8 178.9 398.8 398.9C912.8 733.1 733.9 912 514 912S115.2 733.1 115.2 513.2 294.1 114.3 514 114.3z m0 701.6c166.9 0 302.7-135.8 302.7-302.7S680.9 210.5 514 210.5 211.3 346.3 211.3 513.2 347.1 815.9 514 815.9z" fill="#BDD2EF" p-id="14610"></path><path d="M281.9 554.7L446 718.8c22.9 22.9 60.2 22.9 83.1 0 22.9-22.9 22.9-60.2 0-83.1L465.3 572H694c32.5 0 58.8-26.3 58.8-58.8s-26.3-58.8-58.8-58.8H465.3l63.8-63.8c11.5-11.5 17.2-26.5 17.2-41.5s-5.7-30.1-17.2-41.5c-22.9-22.9-60.2-22.9-83.1 0l-164.1 164c-22.9 23-22.9 60.2 0 83.1z" fill="#28FFCE"></path></svg>
                                <span class="h-full  w-full pb-1">{{.Import}}</span>
                            </button>
                        </div>`;
        return item;
    }
    gridContainer.innerHTML='';
    // Initialize virtual rolling grid
    VirtualScrollGrid({
        container: gridContainer,
        spacerClassNames:'will-change-auto grid grid-cols-5 gap-4 content-start',
        data,
        renderItem: renderGridItem,
        itemsPerRow: 5, // Display 5 per line
        bufferRows:10,
        estimatedHeight: 10, // Estimate height (optimize scrolling)
    });

}
