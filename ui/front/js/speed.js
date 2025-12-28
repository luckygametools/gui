setTimeout(function() {
    //document.getElementById('speed').firstElementChild.firstElementChild.innerHTML=`<img alt="Coming Soon" src="https://steamuserimages-a.akamaihd.net/ugc/2493388494463458467/6D77AD71B02B189F7B640F74B20DB57845642CF2/?imw=1412&imh=2048&ima=fit&impolicy=Letterbox&imcolor=%23000000&letterbox=true" />`
},10)
let SpeedAppsMap=new Map();

(function (){
    let switchBoost = document.getElementById('switchBoost');
    let speedSelectAll=document.getElementById('speedSelectAll');
    switchBoost.addEventListener('change',function (){
        if (switchBoost.checked) {
            let speedAppInfoArray=[];
            for (let speedAppsClz of document.getElementsByClassName('speedAppsClz')) {
                if (speedAppsClz.firstElementChild.checked) {
                    speedAppInfoArray.push(SpeedAppsMap.get(speedAppsClz.firstElementChild.getAttribute('data')))
                }
            }

            if (speedAppInfoArray.length === 0) {
                switchBoost.checked=false

                return
            }

            document.getElementById('startingAcceleration').classList.remove('hidden')

            switchBoost.disabled = true;
            switchBoost.parentElement.parentElement.classList.add('cursor-progress')
            for (let speedAppsClz of document.getElementsByClassName('speedAppsClz')) {
                disableDiv(speedAppsClz)
            }
            disableDiv(speedSelectAll)

            ipc.emit('switchBoost',[JSON.stringify(speedAppInfoArray)],(result=>{
                document.getElementById('startingAcceleration').classList.add('hidden')
                switchBoost.disabled = false;
                switchBoost.parentElement.parentElement.classList.remove('cursor-progress')

                if (result !== "") {
                    switchBoost.checked=false

                    alertMsg(result,5000);
                    for (let speedAppsClz of document.getElementsByClassName('speedAppsClz')) {
                        enableDiv(speedSelectAll)
                    }

                    enableDiv(speedSelectAll)
                    return
                }
                switchBoost.nextElementSibling.classList.remove('bg-gray-500')
                switchBoost.nextElementSibling.classList.add('bg-emerald-500')

                switchBoost.nextElementSibling.nextElementSibling.classList.add('translate-x-14')

                document.getElementById('speeding').classList.remove('hidden')
            }))
        }else{
            ipc.emit('switchBoost',[],(result=>{
                if (result !== "") {
                    alertMsg(result,5000);
                    return
                }
                switchBoost.nextElementSibling.classList.remove('bg-emerald-500')
                switchBoost.nextElementSibling.classList.add('bg-gray-500')

                switchBoost.nextElementSibling.nextElementSibling.classList.remove('translate-x-14')

                for (let speedAppsClz of document.getElementsByClassName('speedAppsClz')) {
                    enableDiv(speedAppsClz)
                }

                enableDiv(speedSelectAll)
                document.getElementById('speeding').classList.add('hidden')

            }))
        }
    })
})();

function speedSelectAllApp(isCheckedAll) {
    for (let speedAppsClz of document.getElementsByClassName('speedAppsClz')) {
        if (speedAppsClz.firstElementChild.checked != isCheckedAll) {
            speedAppsClz.click();
        }
    }
}

function checkSpeed(){
    let switchBoostController=document.getElementById('switchBoostController');
    disableDiv(switchBoostController)

    switchBoostController.firstElementChild.nextElementSibling.classList.remove('cursor-pointer')
    switchBoostController.firstElementChild.nextElementSibling.classList.add('cursor-not-allowed')

    let hasCheck=false;

    for (let speedAppsClz of document.getElementsByClassName('speedAppsClz')) {
        if (speedAppsClz.firstElementChild.checked) {
            hasCheck=true;
            break;

        }
    }

    if (hasCheck){
        enableDiv(switchBoostController)
        switchBoostController.firstElementChild.nextElementSibling.classList.remove('cursor-not-allowed')
        switchBoostController.firstElementChild.nextElementSibling.classList.add('cursor-pointer')
    }

}

function initSpeedAppList(isFlush){
    ipc.emit('getSpeedAppList',[isFlush],function (resultAppsStr) {
        let resultApps=eval(resultAppsStr)
        resultApps.forEach(function (app) {
            SpeedAppsMap.set(app.name,app);
            document.getElementById('speedApps').insertAdjacentHTML('beforeend', `
                <div class="relative h-44 w-36 rounded-lg border-2 border-neutral-700 border-dotted bg-card text-card-foreground shadow-sm col-span-1">
                      <div class="absolute flex items-center">
                        <label class="flex items-center cursor-pointer speedAppsClz">
                            <input type="checkbox" class="hidden" data="${app.name}"
                             onchange="
                                if (this.checked) {
                                    this.nextElementSibling.classList.add('bg-blue-600', 'border-transparent');
                                    this.nextElementSibling.innerHTML = '&#10003;'; // Checkmark
                                } else {
                                    this.nextElementSibling.classList.remove('bg-blue-600', 'border-transparent');
                                    this.nextElementSibling.innerHTML = '';
                                }
                                checkSpeed()
                             "/>
                            <span style="transition: background-color 0.2s ease, border-color 0.2s ease;"
                                    class="w-5 h-5 inline-flex items-center justify-center mr-2 border-2 border-gray-400 rounded text-white text-xs leading-none"></span>
                        </label>
                      </div>
                      <div class="m-2 w-32 h-32">
                            ${app.icoUrl}    
                      </div>
                      <div class="absolute bottom-0 left-0 right-0 flex justify-center items-center text-center ">
                          ${app.name}
                      </div>
                </div>
            `)
        })
    })
}
