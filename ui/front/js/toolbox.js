let timerCodeUI;
setTimeout(function() {
    document.getElementById('toolbox').firstElementChild.firstElementChild.innerHTML=`
    </br>
       <div id="codeUi" class="fixed inset-0 bg-gray-800 bg-opacity-75 flex items-center justify-center z-40 hidden">
            <div class="bg-stone-800/75 rounded-lg shadow-lg w-full max-w-2xl overflow-hidden ">
              <div class="px-4 py-1 flex justify-between items-center">
                <h3 class="font-medium">{{.Mysterious_Code}}: {{.Valid_for}} <span id="codeExpireSec" class="text-red-800">0</span> {{.seconds}}</h3>
                <div class="hover:scale-125  text-4xl  font-medium  text-slate-200" onclick="document.getElementById('codeUi').classList.add('hidden');clearInterval(timerCodeUI);">
                    &times;
                </div>
              </div>
              
              <div class="p-2">
                <div class="p-3 rounded-lg mb-4 border border-gray-200">
                  <p id="codeContent" class="select-all text-sm break-all  text-slate-200 scrollbar-thin" style="max-height: 200px; overflow-y: auto;">{{.No_new_news}}XXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXX</p>
                </div>
                <button id="copyCodeBtn" class="px-4 py-1 text-center rounded-lg bg-green-500 text-slate-200 hover:bg-green-400 shadow-lg shadow-green-500/50" >{{.Copy}}</button>
              </div>
            </div>
       </div>
            <div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 gap-4">
             
               <div class="bg-sky-950 rounded-lg p-4 border-2 border-neutral-700 border-dotted bg-card text-card-foreground shadow-sm hover:shadow-md transition">
                    <div class="flex items-center mb-4">
                        <div class="bg-indigo-50 bg-opacity-25 p-2 rounded-md">
                           <svg class="icon h-6 w-6 text-red-600" viewBox="0 0 1024 1024" xmlns="http://www.w3.org/2000/svg"><path d="M902.491087 715.076138c-0.045025-0.075725-0.091074-0.152473-0.137123-0.231267-22.296819-37.681204-55.691393-62.485123-99.307773-73.736375-42.452881-10.880815-82.696444-5.764284-119.643937 15.166421l0.127913-0.226151c-3.560082 1.832741-7.068999 3.795443-10.514471 5.919826L429.070754 520.724709c0.227174-2.907213 0.350994-5.612834 0.361227-8.137331 0.106424-29.134551-6.921643-55.875588-20.934798-79.907934l248.514004-144.131655c14.560624-8.43716 22.116717-25.234731 18.805298-41.726334-2.915399-14.497179-3.067872-20.019962-3.067872-20.992103 0-22.909779 7.92653-41.497113 24.87862-58.449203 17.066701-17.028838 35.666314-24.954345 58.589396-24.954345 0.051165 0 0.102331 0 0.152473 0 22.744004 0 41.266869 7.92653 58.21896 24.877597 17.041118 17.054421 24.967648 35.667338 24.967648 58.525951s-7.92653 41.444924-24.967648 58.474786c-16.96437 17.003256-35.461653 24.927739-58.21896 24.927739-0.090051-0.024559-0.165776-0.024559-0.217964 0-21.655206 0-39.234583 17.540492-39.271422 39.222303-0.039909 21.681812 17.526165 39.298028 39.207977 39.323611 0.102331 0 0.179079 0 0.280386 0 43.748387 0 82.047668-16.160051 113.789603-47.966455 31.80845-31.80538 47.941895-70.158896 47.941895-113.981984 0-43.798529-16.121166-82.151022-47.941895-114.034173-31.792077-31.807427-70.067822-47.914266-113.739461-47.914266-0.088004 0-0.178055 0-0.268106 0-43.785226 0-82.137719 16.107863-114.03315 47.914266-31.794124 31.806403-47.914266 70.184479-47.914266 114.034173 0 2.530636 0.11461 5.242398 0.331551 8.15575L352.571453 374.303918c-3.478218-2.199085-7.016811-4.242627-10.605545-6.152117 0.110517 0.103354 0.230244 0.214894 0.341784 0.319272-22.514783-12.144598-47.334052-18.323321-74.229608-18.420535-0.091074-0.001023-0.179079-0.001023-0.268106-0.002047-43.672662-0.159636-82.005712 15.808034-113.915469 47.498804-31.936363 31.765471-48.196699 70.060659-48.357358 113.858164-0.161682 43.822065 15.83157 82.234933 47.52234 114.1539 31.625278 31.924083 69.866231 48.226375 113.614617 48.384987 0.102331 0 0.179079 0 0.280386 0 21.682835 0.055259 39.311331-17.497513 39.352263-39.178301 0.041956-21.682835-17.472953-39.288818-39.127136-39.367613-0.053212-0.022513-0.127913-0.021489-0.217964-0.001023-22.757307-0.082888-41.224914-8.075933-58.128909-25.139563-16.977673-17.09126-24.836665-35.70827-24.753777-58.56586 0.084934-22.856567 8.077979-41.441854 25.183566-58.432831 17.012466-16.889669 35.56603-24.74866 58.307987-24.664749 0.051165 0 0.101307 0 0.152473 0 22.921036 0.083911 41.491996 8.079002 58.496276 25.168216 16.889669 17.014512 24.74866 35.628452 24.664749 58.540278-0.00307 0.972141-0.176009 6.493901-3.143597 20.9788-3.372817 16.479323 4.120854 33.30657 18.651802 41.795918l16.782222 9.816576c-0.00307 0.00307-0.00614 0.005117-0.00921 0.008186l2.26253 1.309832 5.119601 2.995217 0.01535-0.021489 243.563248 141.018757-0.024559 0.053212 3.666506 2.054799 1.930979 1.118474 0.01535-0.026606 18.800181 10.536984c14.676257 8.235568 32.980135 6.183839 45.485961-5.064342 10.991332-9.891278 15.667841-12.83533 16.503882-13.329587 19.717064-11.667737 39.749306-14.310937 62.971194-8.355295 23.345708 6.014994 39.639812 17.986653 51.313689 37.712927 0.025583 0.044002 0.052189 0.088004 0.077771 0.132006 11.58178 19.572778 14.19428 39.550785 8.238638 62.772672-5.997598 23.351847-17.980513 39.652092-37.652552 51.293223-19.672038 11.640108-39.705304 14.284331-63.039755 8.29185-23.27203-5.942339-39.511899-17.824971-51.101865-37.411051-0.025583-0.089028-0.064468-0.153496-0.110517-0.187265-11.028171-18.636452-35.075867-24.832572-53.754275-13.82282-18.680455 11.007705-24.894993 35.096333-13.876032 53.769624 0.052189 0.086981 0.091074 0.153496 0.143263 0.2415 22.278399 37.650505 55.691393 62.381769 99.231025 73.501014 43.569308 11.177574 84.793198 5.529947 122.508171-16.787338 37.692461-22.305005 62.49024-55.709813 73.724095-99.331309C930.360831 793.804201 924.731624 752.661152 902.491087 715.076138z" fill="#d81e06"></path></svg>
                        </div>
                        <h3 class="text-2xl">Steam {{.Export_mainfest}}</h3>
                    </div>
                    
                    <div class="relative mb-4">
                        <input id="exportGameAppidInput" type="number" min="10" max="999999999" step="1" placeholder="  {{.Input}} {{.GameId}}"
                               class="no-spinner h-8 w-full pr-4 px-3 py-2 text-2xl bg-stone-700/25
                            focus:ring-offset-2 pl-6 rounded-full border border-gray-300 focus:outline-none focus:ring-1 focus:ring-emerald-500 focus:border-blue-500">
                        <div id="exportInputIcon" class="absolute inset-y-0 left-0 flex items-center pl-2 pointer-events-none">
                            <svg class="w-5 h-5 text-gray-400" fill="currentColor" viewBox="0 0 1024 1024" xmlns="http://www.w3.org/2000/svg">
                                <path fill-rule="evenodd" d="M948.123892 211.223702c12.808724 13.072737 12.69616 34.012651-0.456395 46.973848l-94.620008 93.206822L669.901263 167.419034l97.258091-93.490278c13.225209-12.712533 34.413787-12.329816 47.133483 0.654916L948.123892 211.223702 948.123892 211.223702zM181.171246 657.895835c14.368242-14.760169 32.32215-32.956599 53.865815-54.604642l71.503521-71.820746 79.33079-79.700203 210.574926-211.54502L779.589454 425.202145 569.017598 636.743072l-78.348416 79.69611c-26.120914 25.581632-49.625234 49.037856-70.521147 70.352301-20.891819 21.317515-38.197974 38.862099-51.910277 52.639894-13.712303 13.772678-21.874193 21.643949-24.481577 23.612791-6.52767 5.901407-14.042831 12.134365-22.526039 18.692734-8.488325 6.562463-17.302061 11.80793-26.447349 15.741519-9.136078 4.593622-22.526039 10.165524-40.153512 16.727986-17.628496 6.558369-36.07359 12.951987-55.336306 19.183921-19.261693 6.237051-37.542035 11.648294-54.848189 16.241916-17.301038 4.585435-30.196743 7.53972-38.684044 8.848529-17.632589 1.968841-29.384237-0.655939-35.261085-7.870248-5.875824-7.211239-7.505951-19.34458-4.897543-36.404118 1.308809-9.18315 4.411473-22.460548 9.309016-39.84959 4.894474-17.379832 10.118452-35.416628 15.663748-54.114478 5.555529-18.692734 10.939143-35.911908 16.164145-51.65445 5.223978-15.741519 9.464559-26.564006 12.734022-32.465412 3.916193-9.18315 8.322549-17.550725 13.221116-25.090445 4.897543-7.54893 11.917424-15.907295 21.057595-25.094538C157.666926 682.003905 166.81119 672.656003 181.171246 657.895835L181.171246 657.895835zM461.58068 859.94048l99.540064 0 0 99.55746-99.540064 0L461.58068 859.94048 461.58068 859.94048 461.58068 859.94048zM660.660808 859.94048l99.540064 0 0 99.55746L660.660808 959.49794 660.660808 859.94048 660.660808 859.94048 660.660808 859.94048zM859.741959 859.94048l99.540064 0 0 99.55746-99.540064 0L859.741959 859.94048 859.741959 859.94048 859.741959 859.94048zM859.741959 859.94048" clip-rule="evenodd"></path>
                            </svg>
                        </div>
                        <div id="exportGameClearButton" class="absolute inset-y-0 hidden text-4xl text-gray-500 right-24 flex items-center rounded-r-full hover:scale-125 hover:cursor-pointer z-10">
                            ×
                        </div>
                        <button id="exportGameButton" disabled class="absolute cursor-not-allowed inset-y-0 w-22 right-0 flex items-center px-2 bg-emerald-600/50 rounded-r-full focus:outline-none focus:ring-1 focus:ring-emerald-500">
                            {{.Export}}
                        </button>
                    </div>
                    
                    <p class="text-sm">{{.The_exported_manifest_file_can_be_shared_with_any_user_of_LuckyGameTools_software}}</p>
                </div>
                <div class="bg-sky-950 rounded-lg p-4 border-2 border-neutral-700 border-dotted bg-card text-card-foreground shadow-sm hover:shadow-md transition">
                    <div class="flex items-center mb-4">
                        <div class="bg-indigo-50 bg-opacity-25 p-2 rounded-md">
                           <svg class="icon h-6 w-6 text-red-600" viewBox="0 0 1024 1024" xmlns="http://www.w3.org/2000/svg"><path d="M902.491087 715.076138c-0.045025-0.075725-0.091074-0.152473-0.137123-0.231267-22.296819-37.681204-55.691393-62.485123-99.307773-73.736375-42.452881-10.880815-82.696444-5.764284-119.643937 15.166421l0.127913-0.226151c-3.560082 1.832741-7.068999 3.795443-10.514471 5.919826L429.070754 520.724709c0.227174-2.907213 0.350994-5.612834 0.361227-8.137331 0.106424-29.134551-6.921643-55.875588-20.934798-79.907934l248.514004-144.131655c14.560624-8.43716 22.116717-25.234731 18.805298-41.726334-2.915399-14.497179-3.067872-20.019962-3.067872-20.992103 0-22.909779 7.92653-41.497113 24.87862-58.449203 17.066701-17.028838 35.666314-24.954345 58.589396-24.954345 0.051165 0 0.102331 0 0.152473 0 22.744004 0 41.266869 7.92653 58.21896 24.877597 17.041118 17.054421 24.967648 35.667338 24.967648 58.525951s-7.92653 41.444924-24.967648 58.474786c-16.96437 17.003256-35.461653 24.927739-58.21896 24.927739-0.090051-0.024559-0.165776-0.024559-0.217964 0-21.655206 0-39.234583 17.540492-39.271422 39.222303-0.039909 21.681812 17.526165 39.298028 39.207977 39.323611 0.102331 0 0.179079 0 0.280386 0 43.748387 0 82.047668-16.160051 113.789603-47.966455 31.80845-31.80538 47.941895-70.158896 47.941895-113.981984 0-43.798529-16.121166-82.151022-47.941895-114.034173-31.792077-31.807427-70.067822-47.914266-113.739461-47.914266-0.088004 0-0.178055 0-0.268106 0-43.785226 0-82.137719 16.107863-114.03315 47.914266-31.794124 31.806403-47.914266 70.184479-47.914266 114.034173 0 2.530636 0.11461 5.242398 0.331551 8.15575L352.571453 374.303918c-3.478218-2.199085-7.016811-4.242627-10.605545-6.152117 0.110517 0.103354 0.230244 0.214894 0.341784 0.319272-22.514783-12.144598-47.334052-18.323321-74.229608-18.420535-0.091074-0.001023-0.179079-0.001023-0.268106-0.002047-43.672662-0.159636-82.005712 15.808034-113.915469 47.498804-31.936363 31.765471-48.196699 70.060659-48.357358 113.858164-0.161682 43.822065 15.83157 82.234933 47.52234 114.1539 31.625278 31.924083 69.866231 48.226375 113.614617 48.384987 0.102331 0 0.179079 0 0.280386 0 21.682835 0.055259 39.311331-17.497513 39.352263-39.178301 0.041956-21.682835-17.472953-39.288818-39.127136-39.367613-0.053212-0.022513-0.127913-0.021489-0.217964-0.001023-22.757307-0.082888-41.224914-8.075933-58.128909-25.139563-16.977673-17.09126-24.836665-35.70827-24.753777-58.56586 0.084934-22.856567 8.077979-41.441854 25.183566-58.432831 17.012466-16.889669 35.56603-24.74866 58.307987-24.664749 0.051165 0 0.101307 0 0.152473 0 22.921036 0.083911 41.491996 8.079002 58.496276 25.168216 16.889669 17.014512 24.74866 35.628452 24.664749 58.540278-0.00307 0.972141-0.176009 6.493901-3.143597 20.9788-3.372817 16.479323 4.120854 33.30657 18.651802 41.795918l16.782222 9.816576c-0.00307 0.00307-0.00614 0.005117-0.00921 0.008186l2.26253 1.309832 5.119601 2.995217 0.01535-0.021489 243.563248 141.018757-0.024559 0.053212 3.666506 2.054799 1.930979 1.118474 0.01535-0.026606 18.800181 10.536984c14.676257 8.235568 32.980135 6.183839 45.485961-5.064342 10.991332-9.891278 15.667841-12.83533 16.503882-13.329587 19.717064-11.667737 39.749306-14.310937 62.971194-8.355295 23.345708 6.014994 39.639812 17.986653 51.313689 37.712927 0.025583 0.044002 0.052189 0.088004 0.077771 0.132006 11.58178 19.572778 14.19428 39.550785 8.238638 62.772672-5.997598 23.351847-17.980513 39.652092-37.652552 51.293223-19.672038 11.640108-39.705304 14.284331-63.039755 8.29185-23.27203-5.942339-39.511899-17.824971-51.101865-37.411051-0.025583-0.089028-0.064468-0.153496-0.110517-0.187265-11.028171-18.636452-35.075867-24.832572-53.754275-13.82282-18.680455 11.007705-24.894993 35.096333-13.876032 53.769624 0.052189 0.086981 0.091074 0.153496 0.143263 0.2415 22.278399 37.650505 55.691393 62.381769 99.231025 73.501014 43.569308 11.177574 84.793198 5.529947 122.508171-16.787338 37.692461-22.305005 62.49024-55.709813 73.724095-99.331309C930.360831 793.804201 924.731624 752.661152 902.491087 715.076138z" fill="#d81e06"></path></svg>
                        </div>
                        <h3 class="text-2xl">{{.Generate_Mysterious_Code}}(lgt) </h3>
                    </div>
                    
                    <div class="relative mb-4">
                        <input id="genDrmAppidInput" type="number" min="10" max="999999999" step="1" placeholder="  {{.Input}} {{.GameId}}"
                               class="no-spinner h-8 w-full pr-4 px-3 py-2 text-2xl bg-stone-700/25
                            focus:ring-offset-2 pl-6 rounded-full border border-gray-300 focus:outline-none focus:ring-1 focus:ring-emerald-500 focus:border-blue-500">
                        <div id="genDrmInputIcon" class="absolute inset-y-0 left-0 flex items-center pl-2 pointer-events-none">
                            <svg class="w-5 h-5 text-gray-400" fill="currentColor" viewBox="0 0 1024 1024" xmlns="http://www.w3.org/2000/svg">
                                <path fill-rule="evenodd" d="M948.123892 211.223702c12.808724 13.072737 12.69616 34.012651-0.456395 46.973848l-94.620008 93.206822L669.901263 167.419034l97.258091-93.490278c13.225209-12.712533 34.413787-12.329816 47.133483 0.654916L948.123892 211.223702 948.123892 211.223702zM181.171246 657.895835c14.368242-14.760169 32.32215-32.956599 53.865815-54.604642l71.503521-71.820746 79.33079-79.700203 210.574926-211.54502L779.589454 425.202145 569.017598 636.743072l-78.348416 79.69611c-26.120914 25.581632-49.625234 49.037856-70.521147 70.352301-20.891819 21.317515-38.197974 38.862099-51.910277 52.639894-13.712303 13.772678-21.874193 21.643949-24.481577 23.612791-6.52767 5.901407-14.042831 12.134365-22.526039 18.692734-8.488325 6.562463-17.302061 11.80793-26.447349 15.741519-9.136078 4.593622-22.526039 10.165524-40.153512 16.727986-17.628496 6.558369-36.07359 12.951987-55.336306 19.183921-19.261693 6.237051-37.542035 11.648294-54.848189 16.241916-17.301038 4.585435-30.196743 7.53972-38.684044 8.848529-17.632589 1.968841-29.384237-0.655939-35.261085-7.870248-5.875824-7.211239-7.505951-19.34458-4.897543-36.404118 1.308809-9.18315 4.411473-22.460548 9.309016-39.84959 4.894474-17.379832 10.118452-35.416628 15.663748-54.114478 5.555529-18.692734 10.939143-35.911908 16.164145-51.65445 5.223978-15.741519 9.464559-26.564006 12.734022-32.465412 3.916193-9.18315 8.322549-17.550725 13.221116-25.090445 4.897543-7.54893 11.917424-15.907295 21.057595-25.094538C157.666926 682.003905 166.81119 672.656003 181.171246 657.895835L181.171246 657.895835zM461.58068 859.94048l99.540064 0 0 99.55746-99.540064 0L461.58068 859.94048 461.58068 859.94048 461.58068 859.94048zM660.660808 859.94048l99.540064 0 0 99.55746L660.660808 959.49794 660.660808 859.94048 660.660808 859.94048 660.660808 859.94048zM859.741959 859.94048l99.540064 0 0 99.55746-99.540064 0L859.741959 859.94048 859.741959 859.94048 859.741959 859.94048zM859.741959 859.94048" clip-rule="evenodd"></path>
                            </svg>
                        </div>
                        <div id="genDrmCodeClearButton" class="absolute inset-y-0 hidden text-4xl text-gray-500 right-32 flex items-center rounded-r-full hover:scale-125 hover:cursor-pointer z-10">
                            ×
                        </div>
                        <button id="genDrmCodeButton" disabled class="absolute cursor-not-allowed inset-y-0 w-22 right-0 flex items-center px-2 bg-emerald-600/50 rounded-r-full focus:outline-none focus:ring-1 focus:ring-emerald-500">
                            {{.Generate}}
                        </button>
                    </div>
                    
                    <p class="text-sm">{{.The_Generate_Mysterious_Code_Can_Be_Useful_Activation_Denuvo_Game_On_LuckyGameTools}}</p>
                </div>
                <div class="bg-sky-950 rounded-lg p-4 border-2 border-neutral-700 border-dotted bg-card text-card-foreground shadow-sm hover:shadow-md transition">
                    <div class="flex items-center mb-4">
                        <div class="bg-indigo-50 bg-opacity-25 p-2 rounded-md">
                           <svg class="icon h-6 w-6 text-red-600" viewBox="0 0 1024 1024" xmlns="http://www.w3.org/2000/svg"><path d="M902.491087 715.076138c-0.045025-0.075725-0.091074-0.152473-0.137123-0.231267-22.296819-37.681204-55.691393-62.485123-99.307773-73.736375-42.452881-10.880815-82.696444-5.764284-119.643937 15.166421l0.127913-0.226151c-3.560082 1.832741-7.068999 3.795443-10.514471 5.919826L429.070754 520.724709c0.227174-2.907213 0.350994-5.612834 0.361227-8.137331 0.106424-29.134551-6.921643-55.875588-20.934798-79.907934l248.514004-144.131655c14.560624-8.43716 22.116717-25.234731 18.805298-41.726334-2.915399-14.497179-3.067872-20.019962-3.067872-20.992103 0-22.909779 7.92653-41.497113 24.87862-58.449203 17.066701-17.028838 35.666314-24.954345 58.589396-24.954345 0.051165 0 0.102331 0 0.152473 0 22.744004 0 41.266869 7.92653 58.21896 24.877597 17.041118 17.054421 24.967648 35.667338 24.967648 58.525951s-7.92653 41.444924-24.967648 58.474786c-16.96437 17.003256-35.461653 24.927739-58.21896 24.927739-0.090051-0.024559-0.165776-0.024559-0.217964 0-21.655206 0-39.234583 17.540492-39.271422 39.222303-0.039909 21.681812 17.526165 39.298028 39.207977 39.323611 0.102331 0 0.179079 0 0.280386 0 43.748387 0 82.047668-16.160051 113.789603-47.966455 31.80845-31.80538 47.941895-70.158896 47.941895-113.981984 0-43.798529-16.121166-82.151022-47.941895-114.034173-31.792077-31.807427-70.067822-47.914266-113.739461-47.914266-0.088004 0-0.178055 0-0.268106 0-43.785226 0-82.137719 16.107863-114.03315 47.914266-31.794124 31.806403-47.914266 70.184479-47.914266 114.034173 0 2.530636 0.11461 5.242398 0.331551 8.15575L352.571453 374.303918c-3.478218-2.199085-7.016811-4.242627-10.605545-6.152117 0.110517 0.103354 0.230244 0.214894 0.341784 0.319272-22.514783-12.144598-47.334052-18.323321-74.229608-18.420535-0.091074-0.001023-0.179079-0.001023-0.268106-0.002047-43.672662-0.159636-82.005712 15.808034-113.915469 47.498804-31.936363 31.765471-48.196699 70.060659-48.357358 113.858164-0.161682 43.822065 15.83157 82.234933 47.52234 114.1539 31.625278 31.924083 69.866231 48.226375 113.614617 48.384987 0.102331 0 0.179079 0 0.280386 0 21.682835 0.055259 39.311331-17.497513 39.352263-39.178301 0.041956-21.682835-17.472953-39.288818-39.127136-39.367613-0.053212-0.022513-0.127913-0.021489-0.217964-0.001023-22.757307-0.082888-41.224914-8.075933-58.128909-25.139563-16.977673-17.09126-24.836665-35.70827-24.753777-58.56586 0.084934-22.856567 8.077979-41.441854 25.183566-58.432831 17.012466-16.889669 35.56603-24.74866 58.307987-24.664749 0.051165 0 0.101307 0 0.152473 0 22.921036 0.083911 41.491996 8.079002 58.496276 25.168216 16.889669 17.014512 24.74866 35.628452 24.664749 58.540278-0.00307 0.972141-0.176009 6.493901-3.143597 20.9788-3.372817 16.479323 4.120854 33.30657 18.651802 41.795918l16.782222 9.816576c-0.00307 0.00307-0.00614 0.005117-0.00921 0.008186l2.26253 1.309832 5.119601 2.995217 0.01535-0.021489 243.563248 141.018757-0.024559 0.053212 3.666506 2.054799 1.930979 1.118474 0.01535-0.026606 18.800181 10.536984c14.676257 8.235568 32.980135 6.183839 45.485961-5.064342 10.991332-9.891278 15.667841-12.83533 16.503882-13.329587 19.717064-11.667737 39.749306-14.310937 62.971194-8.355295 23.345708 6.014994 39.639812 17.986653 51.313689 37.712927 0.025583 0.044002 0.052189 0.088004 0.077771 0.132006 11.58178 19.572778 14.19428 39.550785 8.238638 62.772672-5.997598 23.351847-17.980513 39.652092-37.652552 51.293223-19.672038 11.640108-39.705304 14.284331-63.039755 8.29185-23.27203-5.942339-39.511899-17.824971-51.101865-37.411051-0.025583-0.089028-0.064468-0.153496-0.110517-0.187265-11.028171-18.636452-35.075867-24.832572-53.754275-13.82282-18.680455 11.007705-24.894993 35.096333-13.876032 53.769624 0.052189 0.086981 0.091074 0.153496 0.143263 0.2415 22.278399 37.650505 55.691393 62.381769 99.231025 73.501014 43.569308 11.177574 84.793198 5.529947 122.508171-16.787338 37.692461-22.305005 62.49024-55.709813 73.724095-99.331309C930.360831 793.804201 924.731624 752.661152 902.491087 715.076138z" fill="#d81e06"></path></svg>
                        </div>
                        <h3 class="text-2xl">{{.Generate_Mysterious_Code}}(lot) </h3>
                    </div>
                    
                    <div class="relative mb-4">
                        <input id="genOnlineAppidInput" type="number" min="10" max="999999999" step="1" placeholder="  {{.Input}} {{.GameId}}"
                               class="no-spinner h-8 w-full pr-4 px-3 py-2 text-2xl bg-stone-700/25
                            focus:ring-offset-2 pl-6 rounded-full border border-gray-300 focus:outline-none focus:ring-1 focus:ring-emerald-500 focus:border-blue-500">
                        <div id="genOnlineInputIcon" class="absolute inset-y-0 left-0 flex items-center pl-2 pointer-events-none">
                            <svg class="w-5 h-5 text-gray-400" fill="currentColor" viewBox="0 0 1024 1024" xmlns="http://www.w3.org/2000/svg">
                                <path fill-rule="evenodd" d="M948.123892 211.223702c12.808724 13.072737 12.69616 34.012651-0.456395 46.973848l-94.620008 93.206822L669.901263 167.419034l97.258091-93.490278c13.225209-12.712533 34.413787-12.329816 47.133483 0.654916L948.123892 211.223702 948.123892 211.223702zM181.171246 657.895835c14.368242-14.760169 32.32215-32.956599 53.865815-54.604642l71.503521-71.820746 79.33079-79.700203 210.574926-211.54502L779.589454 425.202145 569.017598 636.743072l-78.348416 79.69611c-26.120914 25.581632-49.625234 49.037856-70.521147 70.352301-20.891819 21.317515-38.197974 38.862099-51.910277 52.639894-13.712303 13.772678-21.874193 21.643949-24.481577 23.612791-6.52767 5.901407-14.042831 12.134365-22.526039 18.692734-8.488325 6.562463-17.302061 11.80793-26.447349 15.741519-9.136078 4.593622-22.526039 10.165524-40.153512 16.727986-17.628496 6.558369-36.07359 12.951987-55.336306 19.183921-19.261693 6.237051-37.542035 11.648294-54.848189 16.241916-17.301038 4.585435-30.196743 7.53972-38.684044 8.848529-17.632589 1.968841-29.384237-0.655939-35.261085-7.870248-5.875824-7.211239-7.505951-19.34458-4.897543-36.404118 1.308809-9.18315 4.411473-22.460548 9.309016-39.84959 4.894474-17.379832 10.118452-35.416628 15.663748-54.114478 5.555529-18.692734 10.939143-35.911908 16.164145-51.65445 5.223978-15.741519 9.464559-26.564006 12.734022-32.465412 3.916193-9.18315 8.322549-17.550725 13.221116-25.090445 4.897543-7.54893 11.917424-15.907295 21.057595-25.094538C157.666926 682.003905 166.81119 672.656003 181.171246 657.895835L181.171246 657.895835zM461.58068 859.94048l99.540064 0 0 99.55746-99.540064 0L461.58068 859.94048 461.58068 859.94048 461.58068 859.94048zM660.660808 859.94048l99.540064 0 0 99.55746L660.660808 959.49794 660.660808 859.94048 660.660808 859.94048 660.660808 859.94048zM859.741959 859.94048l99.540064 0 0 99.55746-99.540064 0L859.741959 859.94048 859.741959 859.94048 859.741959 859.94048zM859.741959 859.94048" clip-rule="evenodd"></path>
                            </svg>
                        </div>
                        <div id="genOnlineCodeClearButton" class="absolute inset-y-0 hidden text-4xl text-gray-500 right-32 flex items-center rounded-r-full hover:scale-125 hover:cursor-pointer z-10">
                            ×
                        </div>
                        <button id="genOnlineCodeButton" disabled class="absolute cursor-not-allowed inset-y-0 w-22 right-0 flex items-center px-2 bg-emerald-600/50 rounded-r-full focus:outline-none focus:ring-1 focus:ring-emerald-500">
                            {{.Generate}}
                        </button>
                    </div>
                    
                    <p class="text-sm">{{.The_Generate_Mysterious_Code_Can_Be_Useful_Play_That_Require_Network_Authorization_Verification_SinglePlayer_Games_On_LuckyGameTools}}</p>
                </div>
                
               <div id="offlineButton" class="bg-sky-950 cursor-pointer rounded-lg p-4 border-2 border-neutral-700 border-dotted bg-card text-card-foreground shadow-sm hover:shadow-md transition">
                    <div class="flex items-center mb-4">
                        <div class="bg-indigo-50 bg-opacity-25 p-2 rounded-md">
                            <svg class="icon h-6 w-6 text-red-600" viewBox="0 0 1024 1024" xmlns="http://www.w3.org/2000/svg"><path d="M269.07355585 614.43461201c-7.18951413 0-21.56854242 0-28.75805658-7.18951416l-136.60076889-136.60076889c-93.463684-93.463684-93.463684-251.63299534 0-345.09667925s251.63299534-93.463684 345.09667929 0l136.60076889 136.60076887c14.37902829 14.37902829 14.37902829 35.94757074 0 50.32659905-14.37902829 14.37902829-35.94757074 14.37902829-50.3265991 0L405.67432474 175.87424873c-64.70562736-71.89514153-179.73785379-71.89514153-244.44348116 0s-64.70562736 179.73785379 0 244.44348121l136.60076893 136.60076889c14.37902829 14.37902829 14.37902829 35.94757074 0 50.32659902-7.18951413 0-21.56854242 7.18951413-28.75805666 7.18951416zM707.63391911 966.72080544c-64.70562736 0-129.41125472-28.75805662-172.54833965-71.8951415l-136.60076888-136.6007689c-14.37902829-14.37902829-14.37902829-35.94757074 0-50.32659903s35.94757074-14.37902829 50.32659909 0l136.60076889 136.60076885c64.70562736 64.70562736 179.73785379 64.70562736 244.44348113 0 35.94757074-35.94757074 50.32659905-79.08465571 50.32659913-122.22174056 0-43.13708489-14.37902829-86.27416983-50.32659913-122.22174059L693.25489083 463.45481483c-14.37902829-14.37902829-14.37902829-35.94757074 0-50.32659906s35.94757074-14.37902829 50.32659903 0l136.60076896 136.60076888c43.13708489 43.13708489 71.89514153 107.8427123 71.8951415 172.54833965s-28.75805662 129.41125472-71.8951415 172.54833964c-43.13708489 50.32659905-100.65319813 71.89514153-172.54833971 71.8951415z m50.32659912-675.81433025c-7.18951413 0-21.56854242 0-28.75805666-7.18951416-14.37902829-14.37902829-14.37902829-35.94757074 0-50.32659904l93.46368399-93.46368402c14.37902829-14.37902829 35.94757074-14.37902829 50.32659904 0s14.37902829 35.94757074 0 50.32659909L779.52906065 283.71696103c0 7.18951413-14.37902829 7.18951413-21.56854242 7.18951416z m-71.89514156-93.46368398c-21.56854242 0-35.94757074-14.37902829-35.94757075-35.94757077V32.08396572c0-21.56854242 14.37902829-35.94757074 35.94757075-35.94757077s35.94757074 14.37902829 35.94757076 35.94757077v129.41125472c0 14.37902829-14.37902829 35.94757074-35.94757076 35.94757077z m301.95959439 172.54833961h-129.41125471c-21.56854242 0-35.94757074-14.37902829-35.94757079-35.94757071s14.37902829-35.94757074 35.94757079-35.94757077h129.41125471c21.56854242 0 35.94757074 14.37902829 35.94757076 35.94757077s-21.56854242 35.94757074-35.94757076 35.94757071z m-805.22558501 503.26599066c-7.18951413 0-21.56854242 0-28.75805658-7.18951415-14.37902829-14.37902829-14.37902829-35.94757074 0-50.32659906l93.46368395-93.46368397c14.37902829-14.37902829 35.94757074-14.37902829 50.32659909 0s14.37902829 35.94757074 0 50.32659904l-93.463684 93.46368399s-14.37902829 7.18951413-21.56854246 7.18951415z m165.3588255 136.6007689c-21.56854242 0-35.94757074-14.37902829-35.94757075-35.94757077v-129.41125475c0-21.56854242 14.37902829-35.94757074 35.94757075-35.94757073s35.94757074 14.37902829 35.94757078 35.94757073v129.41125475c0 14.37902829-21.56854242 35.94757074-35.94757078 35.94757077z m-172.54833962-301.95959437H46.19861717c-21.56854242 0-35.94757074-14.37902829-35.94757076-35.94757078s14.37902829-35.94757074 35.94757076-35.94757078h129.41125476c21.56854242 0 35.94757074 14.37902829 35.94757073 35.94757078s-21.56854242 35.94757074-35.94757073 35.94757078z" fill="#d81e06"></path></svg>
                        </div>
                          <h3 class="ml-3 text-2xl">{{.One_click_Offline_game_platform}}</h3>
                    </div>
                    
                    <p class="text-sm">{{.Current_support_game_platform}}:UPLAY</p>
                </div>
            </div>
    <img class="opacity-25 rounded-full top-1 absolute z-10 pointer-events-none" src="https://images.steamusercontent.com/ugc/47958532933182797/04B2AF322AA12124034AF4B18D39ADEAEE1E3D7F/">
    `

    {
        var offlineButtonEml = document.getElementById('offlineButton');
        offlineButtonEml.addEventListener('click', function () {
            offlineButtonEml.classList.remove("cursor-pointer")
            offlineButtonEml.classList.add("cursor-progress")
            offlineButtonEml.disabled = true
            ipc.emit('offlineGamePlatform', (retVal => {
                offlineButtonEml.classList.remove("cursor-progress")
                offlineButtonEml.classList.add("cursor-pointer")
                offlineButtonEml.disabled = false
                if (retVal !== "") {
                    alertMsg(retVal, 5000);
                } else {
                    showMsg("{{.Offline_Success_Please_Check_Game_Platform}}", 5000);

                }
            }))
        })

    }

    {
        var exportGameAppidInput = document.getElementById('exportGameAppidInput')
        var exportGameClearButton = document.getElementById('exportGameClearButton')
        var exportGameButton = document.getElementById('exportGameButton')
        var exportInputIcon = document.getElementById('exportInputIcon')

        exportGameAppidInput.addEventListener('keypress', function (event) {
            if (event.key === 'Enter') {
                exportGameButton.click();
            }
        })

        exportGameAppidInput.addEventListener('input', function () {
            if (exportGameAppidInput.value.trim() === "") {
                exportGameClearButton.classList.add('hidden')
                exportInputIcon.classList.remove('hidden')
                exportGameButton.classList.add("cursor-not-allowed")
                exportGameButton.disabled = true
            } else {
                exportGameClearButton.classList.remove('hidden')
                exportInputIcon.classList.add('hidden')
                exportGameButton.classList.remove("cursor-not-allowed")
                exportGameButton.disabled = false
            }
        })

        exportGameClearButton.addEventListener('click', function () {
            exportGameAppidInput.value = ''
            exportGameClearButton.classList.add('hidden')
            exportInputIcon.classList.remove('hidden')
            exportGameButton.classList.add("cursor-not-allowed")
            exportGameButton.disabled = true
        })

        exportGameButton.addEventListener('mouseover', function () {
            let exportInputVal = exportGameAppidInput.value.trim();

            if (exportInputVal !== "") {
                exportGameButton.classList.remove("bg-emerald-600/50")
                if (gameMap.has(Number(exportInputVal))) {
                    exportGameButton.classList.add("bg-yellow-500/50")
                } else {
                    exportGameButton.classList.add("bg-emerald-500/50")
                }
            }
        })

        exportGameButton.addEventListener('mouseout', function () {
            exportGameButton.classList.remove("bg-yellow-500/50")
            exportGameButton.classList.remove("bg-emerald-500/50")

            exportGameButton.classList.add("bg-emerald-600/50")
        })

        exportGameButton.addEventListener('click', function () {
            exportGameButton.classList.add("cursor-progress")
            exportGameButton.disabled = true
            ipc.emit('exportSteamGame', [exportGameAppidInput.value.trim()], (retVal => {
                exportGameButton.classList.remove("cursor-progress")
                exportGameButton.disabled = false
                if (retVal.indexOf(":)") !== -1) {
                    showMsg(retVal, 5000);
                } else {
                    alertMsg(retVal, 5000);
                }
            }))
        })
    }

    {
        var genDrmGameAppidInput = document.getElementById('genDrmAppidInput')
        var genDrmGameClearButton = document.getElementById('genDrmCodeClearButton')
        var genDrmGameButton = document.getElementById('genDrmCodeButton')
        var genDrmInputIcon = document.getElementById('genDrmInputIcon')

        genDrmGameAppidInput.addEventListener('keypress', function (event) {
            if (event.key === 'Enter') {
                genDrmGameButton.click();
            }
        })

        genDrmGameAppidInput.addEventListener('input', function () {
            if (genDrmGameAppidInput.value.trim() === "") {
                genDrmGameClearButton.classList.add('hidden')
                genDrmInputIcon.classList.remove('hidden')
                genDrmGameButton.classList.add("cursor-not-allowed")
                genDrmGameButton.disabled = true
            } else {
                genDrmGameClearButton.classList.remove('hidden')
                genDrmInputIcon.classList.add('hidden')
                genDrmGameButton.classList.remove("cursor-not-allowed")
                genDrmGameButton.disabled = false
            }
        })

        genDrmGameClearButton.addEventListener('click', function () {
            genDrmGameAppidInput.value = ''
            genDrmGameClearButton.classList.add('hidden')
            genDrmInputIcon.classList.remove('hidden')
            genDrmGameButton.classList.add("cursor-not-allowed")
            genDrmGameButton.disabled = true
        })

        genDrmGameButton.addEventListener('mouseover', function () {
            let exportInputVal = genDrmGameAppidInput.value.trim();

            if (exportInputVal !== "") {
                genDrmGameButton.classList.remove("bg-emerald-600/50")
                if (gameMap.has(Number(exportInputVal))) {
                    genDrmGameButton.classList.add("bg-yellow-500/50")
                } else {
                    genDrmGameButton.classList.add("bg-emerald-500/50")
                }
            }
        })

        genDrmGameButton.addEventListener('mouseout', function () {
            genDrmGameButton.classList.remove("bg-yellow-500/50")
            genDrmGameButton.classList.remove("bg-emerald-500/50")

            genDrmGameButton.classList.add("bg-emerald-600/50")
        })

        genDrmGameButton.addEventListener('click', function () {
            genDrmGameButton.classList.add("cursor-progress")
            genDrmGameButton.disabled = true
            ipc.emit('genDrmSteamGame', [genDrmGameAppidInput.value.trim()], (retVal => {
                genDrmGameButton.classList.remove("cursor-progress")
                genDrmGameButton.disabled = false
                if (retVal.commonRetVal.success) {
                    //show code
                    document.getElementById('codeUi').classList.remove('hidden');
                    document.getElementById('codeContent').innerHTML=retVal.code;

                    const codeExpireSecEl = document.getElementById('codeExpireSec');
                    let sec = retVal.expireSec; // Initial seconds
                    codeExpireSecEl.textContent = sec; // Display once first
                    timerCodeUI= setInterval(() => {
                        sec--;
                        if (sec <= 0) {
                            sec = 0;
                            clearInterval(timerCodeUI);
                        }
                        codeExpireSecEl.textContent = sec;
                    }, 1000);
                }else{
                    alertMsg(retVal.commonRetVal.reason, 5000);
                }
            }))
        })
    }

    {

        var genOnlineAppidInput = document.getElementById('genOnlineAppidInput')
        var genOnlineCodeClearButton = document.getElementById('genOnlineCodeClearButton')
        var genOnlineCodeButton = document.getElementById('genOnlineCodeButton')
        var genOnlineInputIcon = document.getElementById('genOnlineInputIcon')

        genOnlineAppidInput.addEventListener('keypress', function (event) {
            if (event.key === 'Enter') {
                genOnlineCodeButton.click();
            }
        })

        genOnlineAppidInput.addEventListener('input', function () {
            if (genOnlineAppidInput.value.trim() === "") {
                genOnlineCodeClearButton.classList.add('hidden')
                genOnlineInputIcon.classList.remove('hidden')
                genOnlineCodeButton.classList.add("cursor-not-allowed")
                genOnlineCodeButton.disabled = true
            } else {
                genOnlineCodeClearButton.classList.remove('hidden')
                genOnlineInputIcon.classList.add('hidden')
                genOnlineCodeButton.classList.remove("cursor-not-allowed")
                genOnlineCodeButton.disabled = false
            }
        })

        genOnlineCodeClearButton.addEventListener('click', function () {
            genOnlineAppidInput.value = ''
            genOnlineCodeClearButton.classList.add('hidden')
            genOnlineInputIcon.classList.remove('hidden')
            genOnlineCodeButton.classList.add("cursor-not-allowed")
            genOnlineCodeButton.disabled = true
        })

        genOnlineCodeButton.addEventListener('mouseover', function () {
            let exportInputVal = genOnlineAppidInput.value.trim();

            if (exportInputVal !== "") {
                genOnlineCodeButton.classList.remove("bg-emerald-600/50")
                if (gameMap.has(Number(exportInputVal))) {
                    genOnlineCodeButton.classList.add("bg-yellow-500/50")
                } else {
                    genOnlineCodeButton.classList.add("bg-emerald-500/50")
                }
            }
        })

        genOnlineCodeButton.addEventListener('mouseout', function () {
            genOnlineCodeButton.classList.remove("bg-yellow-500/50")
            genOnlineCodeButton.classList.remove("bg-emerald-500/50")

            genOnlineCodeButton.classList.add("bg-emerald-600/50")
        })

        genOnlineCodeButton.addEventListener('click', function () {
            genOnlineCodeButton.classList.add("cursor-progress")
            genOnlineCodeButton.disabled = true
            ipc.emit('genOnlineSteamGame', [genOnlineAppidInput.value.trim()], (retVal => {
                genOnlineCodeButton.classList.remove("cursor-progress")
                genOnlineCodeButton.disabled = false
                if (retVal.commonRetVal.success) {
                    //show code
                    document.getElementById('codeUi').classList.remove('hidden');
                    document.getElementById('codeContent').innerHTML=retVal.code;

                    const codeExpireSecEl = document.getElementById('codeExpireSec');
                    let sec = retVal.expireSec; // 初始秒数
                    codeExpireSecEl.textContent = sec; // 先显示一次

                    timerCodeUI = setInterval(() => {
                        sec--;
                        if (sec <= 0) {
                            sec = 0;
                            clearInterval(timerCodeUI);
                        }
                        codeExpireSecEl.textContent = sec;
                    }, 1000);
                }else{
                    alertMsg(retVal.commonRetVal.reason, 5000);
                }
            }))
        })
    }

    {
        document.getElementById('copyCodeBtn').addEventListener('click',function () {
            const text = document.getElementById("codeContent").innerText;
            copyFallback(text);
        })
    }
},10)