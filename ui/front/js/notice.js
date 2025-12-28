let notices=[]
let nowNoticeIndex=0;

function showNotice(){
    createOrShowNoticeUi();

    ipc.emit('getSysAd',(userSysAd)=>{
        try {
            console.log(userSysAd)
            notices=[];
            nowNoticeIndex=0
            if(userSysAd==undefined||userSysAd==null||userSysAd.noticeOfSeens==undefined||userSysAd.noticeOfSeens==null||userSysAd.noticeOfSeens.length==0){
                document.getElementById('noticeContent').textContent='{{.No_new_news}}';
                return
            }

            userSysAd.noticeOfSeens.forEach(function (noticeOfSeen) {
                if (!noticeOfSeen.viewed&&noticeOfSeen.notice!='Wellcome To Lucky Game Tools'&&noticeOfSeen.notice!='Just for test') {
                    notices.push(noticeOfSeen.notice)
                }
            })

            reviewNoticeContent();
        }catch (e){
            console.log(e.message)
        }
    });
}

function redNotice(userSysAd){
    if(userSysAd==undefined||userSysAd==null||userSysAd.noticeOfSeens==undefined||userSysAd.noticeOfSeens==null||userSysAd.noticeOfSeens.length==0){
        return
    }
    userSysAd.noticeOfSeens.forEach(function (noticeOfSeen) {
        if (!noticeOfSeen.viewed&&noticeOfSeen.notice!='Wellcome To Lucky Game Tools'&&noticeOfSeen.notice!='Just for test') {
            notices.push(noticeOfSeen.notice)
        }
    })

    if (notices.length === 0) {
        return;
    }

    let notifyIco = document.getElementById('notifyIco');
    notifyIco.firstElementChild.setAttribute('fill', '#AF1111')

    showNotice()
}

function updateVersionNotice(){
    let notifyIco = document.getElementById('notifyIco');
    notifyIco.firstElementChild.setAttribute('fill', '#AF1111')
    if (notifyIco.childElementCount === 1) {
        notifyIco.insertAdjacentHTML('beforeend', `
                 <title>{{.New_Version}}, {{.Need_to_restart_the_application_to_be_available}}</title>
                `);
    }
}

function reviewNoticeContent(){
    var noticeContentElm = document.getElementById('noticeContent');
    var prevBtnElm = document.getElementById('prevBtn');
    var nextBtnElm = document.getElementById('nextBtn');

    console.log(nowNoticeIndex)
    if (nowNoticeIndex >= notices.length - 1) {
        nowNoticeIndex=notices.length - 1
    }

    if(notices.length===0){
        nowNoticeIndex=0
        noticeContentElm.textContent='{{.No_new_news}}';

        let notifyIco = document.getElementById('notifyIco');
        notifyIco.firstElementChild.setAttribute('fill', '#ffffff')
    }else{
        noticeContentElm.innerHTML=notices[nowNoticeIndex];
    }

    prevBtnElm.disabled= (nowNoticeIndex === 0);

    if (nowNoticeIndex === 0) {
        prevBtnElm.classList.add('cursor-not-allowed')
    }else{
        prevBtnElm.classList.remove('cursor-not-allowed')
    }

    nextBtnElm.disabled= (nowNoticeIndex === notices.length-1);
    if (nowNoticeIndex >= notices.length - 1) {
        nextBtnElm.classList.add('cursor-not-allowed')
    }else {
        nextBtnElm.classList.remove('cursor-not-allowed')
    }

    document.getElementById('markAsReadBtn').classList.remove('cursor-not-allowed');
    document.getElementById('markAsReadBtn').disabled=false;
    if (notices.length === 0) {
        document.getElementById('markAsReadBtn').classList.add('cursor-not-allowed');
        document.getElementById('markAsReadBtn').disabled=true;
    }
}

function closeNoticeUi(){
    document.getElementById('notice').classList.add('hidden')
}

function createOrShowNoticeUi(){
    let noticeElm = document.getElementById('notice');
    if (noticeElm != null) {
        noticeElm.classList.remove('hidden')
        return
    }

    let newDiv = document.createElement('div');
    newDiv.innerHTML = `  
  <div id="notice" class="fixed inset-0 bg-gray-800 bg-opacity-75 flex items-center justify-center z-40 text-slate-200">
    <div class="bg-stone-800/75 rounded-lg shadow-lg w-full max-w-md overflow-hidden ">
      <div class="px-4 py-1 flex justify-between items-center">
        <h3 class="font-medium">{{.Notice}}</h3>
        <div id="closeNotice" class=" hover:scale-125  text-4xl  font-medium"
                    onclick="closeNoticeUi()">&times;</div>
      </div>
      
      <div class="p-2">
        <div class="p-3 rounded-lg mb-4 border border-gray-200">
          <p id="noticeContent" class="break-all">{{.No_new_news}}</p>
        </div>
        
        <!-- 消息計數和導航 -->
        <div class="flex justify-between items-center text-sm mb-4">
          <span>
            <button id="markAsReadBtn" disabled class="cursor-not-allowed px-4 py-1 text-center rounded-lg bg-red-500  hover:bg-red-400 shadow-lg shadow-red-500/50" >{{.Mark_As_Read}}</button>
          </span>
          <div class="flex space-x-2">
            <button id="prevBtn" class="px-2 py-1  flex items-center  rounded-lg bg-emerald-500  hover:bg-emerald-400 shadow-lg shadow-emerald-500/50" >{{.Previous}}</button>

            <button id="nextBtn" class="px-2 py-1  flex items-center  rounded-lg bg-emerald-500  hover:bg-emerald-400 shadow-lg shadow-emerald-500/50" >{{.Next}}</button>
          </div>
        </div>
      </div>
 
    </div>
  </div>`

    document.body.firstElementChild.appendChild(newDiv);
    noticeElm = document.getElementById('notice');

    window.addEventListener('click', (event) => {
        if (event.target === noticeElm) {
            closeNoticeUi();
        }
    });

    var prevBtnElm = document.getElementById('prevBtn');
    var nextBtnElm = document.getElementById('nextBtn');

    prevBtnElm.addEventListener('click',function (){
        nowNoticeIndex--;
        reviewNoticeContent();
    })
    nextBtnElm.addEventListener('click',function (){
        nowNoticeIndex++;
        reviewNoticeContent()
    })

    document.getElementById('markAsReadBtn').addEventListener('click',function (){
        ipc.emit('markAsRead',[notices[nowNoticeIndex]],(result=>{
            notices.splice(nowNoticeIndex, 1);
            reviewNoticeContent();
        }))
    })
}
