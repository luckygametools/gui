function createOrShowSettingUi(){
    let settingElm = document.getElementById('setting');
    if (settingElm != null) {
        settingElm.classList.remove('hidden')
        return
    }

    let newDiv = document.createElement('div');
    newDiv.innerHTML = `
    <!-- Modal -->
    <div id="setting" class="fixed inset-0 bg-gray-800 bg-opacity-75 flex items-center justify-center z-40 text-slate-200">
        <div class="bg-stone-800/75 rounded-lg w-full max-w-3xl mx-4 p-6">
            <div class="flex justify-between items-center border-b pb-4">
                <h2 class="text-2xl font-semibold ">{{.Settings}}</h2>
                <div id="closeSetting" class=" hover:scale-125  text-4xl"
                    onclick="document.getElementById('setting').classList.add('hidden')">&times;</div>
            </div>

            <!-- Settings Options -->
            <div class="mt-4 space-y-4">
                <!-- General Settings -->
                <div class=" border-b pb-4 border-dashed ">
                    <h3 class="text-lg font-semibold ">{{.General}}</h3>
                    <div class="mt-2 space-y-2">
                        <!--<div class="flex items-center justify-between">
                            <div class="flex flex-1 space-x-1">
                                <svg class="icon flex pt-1" viewBox="0 0 1024 1024" xmlns="http://www.w3.org/2000/svg" width="20" height="20"><path d="M512 88.086022c234.121634 0 423.913978 189.792344 423.913978 423.913978l-0.022021 4.073978-0.027527 2.092044-0.088086 4.299698-0.137634 4.437334-0.192688 4.569462-0.236732 4.67957-0.29729 4.800688-0.545032 7.388215-0.44043 5.03742-0.495484 5.12-0.561549 5.197075-0.627613 5.257634-0.335827 2.648086-0.72671 5.340215c-0.253247 1.789247-0.517505 3.578495-0.79828 5.384258l-0.869849 5.417291-0.94142 5.439312-1.018494 5.461333-0.539527 2.730667-1.134108 5.472344a381.027097 381.027097 0 0 1-1.585548 7.052387l-1.139613 4.69058c-0.192688 0.781763-0.385376 1.563527-0.589075 2.339785l-1.227699 4.663054a320.423914 320.423914 0 0 1-2.659097 9.249032l-1.431398 4.569463c-14.143312 43.987957-37.926538 82.107183-76.508215 91.994838-25.187097 6.457806-56.259441 4.23914-89.187097-1.266236l-6.606451-1.139613-6.656-1.222194-6.683527-1.288258-6.716559-1.343311-6.733075-1.398366-6.749592-1.431398-12.414623-2.71415-26.739613-5.929291-11.368603-2.460903-5.632-1.189161-8.368172-1.712172-5.532903-1.084559-5.472344-1.035011-5.422796-0.974452-5.362236-0.908387-5.296172-0.842323-5.230108-0.759741a341.938925 341.938925 0 0 0-10.24-1.277248l-4.993376-0.500989c-27.251613-2.482925-50.588903-0.423914-66.637075 10.68043-11.241978 7.773591-11.286022 20.413935-6.110968 35.372043l0.968946 2.664602 0.523011 1.348817 1.112086 2.730667c0.198194 0.456946 0.390882 0.919398 0.594581 1.376344l1.244215 2.791226 2.020473 4.250151 1.431398 2.873806 1.486451 2.901333 3.138065 5.874237 3.292215 5.945806 10.548301 18.652215 2.405849 4.332732 2.339785 4.305204 1.084559 2.048 2.10856 4.073978c6.848688 13.510194 11.875097 26.321204 11.875096 37.07871l-0.01101 1.690151-0.077076 3.385806a143.888516 143.888516 0 0 1-0.704688 10.146409l-0.396387 3.358279C566.982194 904.004817 548.814452 935.913978 512 935.913978c-234.121634 0-423.913978-189.792344-423.913978-423.913978s189.792344-423.913978 423.913978-423.913978z m0 66.064516c-197.637505 0-357.849462 160.211957-357.849462 357.849462 0 193.67914 153.875269 351.424688 346.034924 357.656774l3.881291 0.093592 0.176172-0.550538c1.084559-3.622538 1.926882-8.313118 2.27372-13.587269l0.110108-2.224172-0.253248-0.693677-0.578064-1.458925-0.737721-1.723183-0.759742-1.67914-1.266236-2.670107-1.475441-2.92886-2.339785-4.442839-2.092043-3.853764-4.283183-7.635957-6.843182-12.067784-2.758194-4.932818-3.782194-6.909247-2.301247-4.32172c-7.746065-14.77643-12.442151-26.001892-15.965591-39.115699-10.262022-38.17428-1.811269-76.965161 33.913118-101.678796 30.086882-20.810323 65.497462-26.007398 108.676129-22.280258 2.240688 0.198194 4.448344 0.401892 6.644989 0.627613l6.485334 0.715699 4.822709 0.605591 4.888774 0.671656 4.993377 0.748731 3.413333 0.550538 5.285161 0.897376 5.521893 0.990968 5.802667 1.09557 6.132989 1.205677 6.501849 1.321291 9.337119 1.959914 7.558881 1.624086 19.775312 4.349247 17.380473 3.853763 9.882151 2.136086 5.681548 1.189162 8.192 1.657118 5.230108 1.018495 5.064946 0.946924 4.89428 0.88086 4.718107 0.814796 4.558452 0.743226 4.39329 0.671656 6.28714 0.886366 3.996903 0.506494 3.842753 0.44043 5.483355 0.534022 3.468387 0.275269 3.330752 0.209204 1.60757 0.077075 3.121549 0.110108 2.978408 0.044043h1.442409l2.780215-0.055054c1.816774-0.055054 3.539957-0.154151 5.175054-0.291785l2.405849-0.247742 2.284731-0.308301c1.849806-0.275269 3.578495-0.627613 5.19157-1.046022 8.368172-2.147097 20.127656-17.413505 30.059355-48.337204C864.520258 587.48972 869.849462 546.683871 869.849462 512c0-197.637505-160.211957-357.849462-357.849462-357.849462zM258.752688 462.451613c30.406194 0 55.053763 24.64757 55.053764 55.053763s-24.64757 55.053763-55.053764 55.053764-55.053763-24.64757-55.053763-55.053764 24.64757-55.053763 55.053763-55.053763z m467.956989-126.623656c30.406194 0 55.053763 24.64757 55.053764 55.053763s-24.64757 55.053763-55.053764 55.053764-55.053763-24.64757-55.053763-55.053764 24.64757-55.053763 55.053763-55.053763zM335.827957 269.763441c30.406194 0 55.053763 24.64757 55.053763 55.053763s-24.64757 55.053763-55.053763 55.053764-55.053763-24.64757-55.053763-55.053764 24.64757-55.053763 55.053763-55.053763z m209.204301-71.569893c30.406194 0 55.053763 24.64757 55.053764 55.053764s-24.64757 55.053763-55.053764 55.053763-55.053763-24.64757-55.053763-55.053763 24.64757-55.053763 55.053763-55.053764z" fill="#DFFFFF" p-id="12244"></path></svg>
                                <label for="theme" class="">{{.Theme}}</label>
                            </div>
                            <select id="theme" disabled class="cursor-not-allowed appearance-none w-48 rounded-lg px-3 py-1 bg-gray-800 
                                    focus:ring-offset-2 border border-gray-300 focus:outline-none focus:ring-1 focus:ring-emerald-500 focus:border-blue-500">
                                <option value="dark">Dark</option>
                                <option value="light">Light</option>
                                <option value="system">System</option>
                            </select>
                        </div>-->
                        <div class="flex items-center justify-between">
                            <div class="flex flex-1 space-x-1">
                                <svg class="icon flex  pt-1" viewBox="0 0 1024 1024"  width="20" height="20" xmlns="http://www.w3.org/2000/svg"><path d="M511.488 0C228.864 0 0 229.376 0 512s228.864 512 511.488 512C794.624 1024 1024 794.624 1024 512S794.624 0 511.488 0z m354.816 307.2h-151.04a801.28 801.28 0 0 0-70.656-182.272A411.136 411.136 0 0 1 866.304 307.2zM512 104.448c42.496 61.44 75.776 129.536 97.792 202.752H414.208C436.224 233.984 469.504 165.888 512 104.448zM115.712 614.4C107.52 581.632 102.4 547.328 102.4 512s5.12-69.632 13.312-102.4h173.056c-4.096 33.792-7.168 67.584-7.168 102.4 0 34.816 3.072 68.608 7.168 102.4H115.712z m41.984 102.4h151.04c16.384 64 39.936 125.44 70.656 182.272A408.9344 408.9344 0 0 1 157.696 716.8z m151.04-409.6H157.696a408.9344 408.9344 0 0 1 221.696-182.272A801.28 801.28 0 0 0 308.736 307.2zM512 919.552c-42.496-61.44-75.776-129.536-97.792-202.752h195.584c-22.016 73.216-55.296 141.312-97.792 202.752zM631.808 614.4H392.192c-4.608-33.792-8.192-67.584-8.192-102.4 0-34.816 3.584-69.12 8.192-102.4h239.616c4.608 33.28 8.192 67.584 8.192 102.4 0 34.816-3.584 68.608-8.192 102.4z m12.8 284.672c30.72-56.832 54.272-118.272 70.656-182.272h151.04a411.136 411.136 0 0 1-221.696 182.272zM735.232 614.4c4.096-33.792 7.168-67.584 7.168-102.4 0-34.816-3.072-68.608-7.168-102.4h173.056c8.192 32.768 13.312 67.072 13.312 102.4s-5.12 69.632-13.312 102.4h-173.056z" fill="#DFFFFF" p-id="11155"></path></svg>                            
                                <label for="language" class="">{{.Language}}</label>
                            </div>
                            <select id="language" class="appearance-none w-48 rounded-lg px-3 py-1 bg-gray-800 
                                     border border-blue-300 focus:outline-none focus:ring-1 focus:ring-emerald-500 focus:border-blue-500"
                                    onchange="ipc.emit('changeI18n',[this.value]);">
                                {{.LanguageMap}}
                            </select>
                        </div>
                        <div class="flex items-center justify-between">
                            <div class="flex flex-1 space-x-1">
                                <svg class="icon flex  pt-1" viewBox="0 0 1024 1024" xmlns="http://www.w3.org/2000/svg" width="20" height="20"><path d="M533.6 960A435.52 435.52 0 0 1 112 419.36 436.96 436.96 0 0 1 414.56 106.88a22.4 22.4 0 1 1 11.84 43.2 392 392 0 0 0-272 279.68A390.24 390.24 0 1 0 628.8 147.04 22.24 22.24 0 1 1 640 104 434.72 434.72 0 0 1 533.6 960z m0 0" fill="#DFFFFF" ></path><path d="M532.8 548.16a21.92 21.92 0 0 1-22.24-22.24V320a22.24 22.24 0 1 1 44.64 0v205.76a21.92 21.92 0 0 1-22.24 22.24z m0 0" fill="#DFFFFF"></path><path d="M534.72 754.24a228.32 228.32 0 0 1-123.52-420.48 22.08 22.08 0 0 1 23.84 37.28 183.84 183.84 0 1 0 283.52 154.72 185.76 185.76 0 0 0-84-154.72 22.56 22.56 0 0 1 24.48-37.92 228.8 228.8 0 0 1-124.32 421.12z m-148.8-456.16a12.64 12.64 0 0 1-5.28 0 22.24 22.24 0 0 1-16-26.72l36.96-147.36a22.24 22.24 0 1 1 43.2 10.4l-37.12 146.56a22.24 22.24 0 0 1-21.6 17.12z m0 0" fill="#DFFFFF" ></path><path d="M420.48 151.52a12.64 12.64 0 0 1-5.28 0L268.64 113.6a22.24 22.24 0 1 1 10.4-43.2l146.56 37.28a22.24 22.24 0 0 1-5.28 43.84z m0 0" fill="#DFFFFF"></path></svg>
                                <label>{{.Start_with_the_system}}</label>
                            </div>
                            <label for="switchAutoStartBySys" class="flex items-center cursor-pointer">
                                <!-- Switch Container -->
                                <div class="relative">
                                    <!-- Input -->
                                    <input id="switchAutoStartBySys" type="checkbox" class="sr-only">
                                    <!-- Slider -->
                                    <div class="bg-gray-500 w-48 h-8 rounded-full"></div>
                                    <!-- Dot -->
                                    <div class="will-change-transform absolute left-1 top-1 bg-slate-200 w-6 h-6 rounded-full transition transform"></div>
                                </div>
                            </label>
                        </div>
                        <div class="flex items-center justify-between">
                            <div class="flex flex-1 space-x-1">
                                <svg class="icon  flex  pt-1" viewBox="0 0 1024 1024" xmlns="http://www.w3.org/2000/svg" width="20" height="20"><path d="M639.488 863.232H198.144c-8.704 0-15.36-6.656-15.36-15.36V362.496c0-111.104 90.624-201.728 201.728-201.728h441.344c8.704 0 15.36 6.656 15.36 15.36v485.888c-0.512 111.104-91.136 201.216-201.728 201.216z m-425.984-30.72h425.472c93.696 0 170.496-76.288 171.008-170.496V191.488H384.512c-94.208 0-171.008 76.288-171.008 171.008v470.016z" fill="#DFFFFF"></path><path d="M635.904 527.36H388.096c-8.704 0-15.36-6.656-15.36-15.36s6.656-15.36 15.36-15.36h248.32c8.704 0 15.36 6.656 15.36 15.36-0.512 8.704-7.168 15.36-15.872 15.36z" fill="#DFFFFF"></path></svg>
                                <label>{{.Start_Minimized}}</label>
                            </div>
                            <label for="switchStartMinimized" class="flex items-center cursor-pointer">
                                <!-- Switch Container -->
                                <div class="relative">
                                    <!-- Input -->
                                    <input id="switchStartMinimized" type="checkbox" class="sr-only">
                                    <!-- Slider -->
                                    <div class="bg-gray-500 w-48 h-8 rounded-full"></div>
                                    <!-- Dot -->
                                    <div class="will-change-transform absolute left-1 top-1 bg-slate-200 w-6 h-6 rounded-full transition transform"></div>
                                </div>
                            </label>
                        </div>
                        <div class="flex items-center justify-between">
                            <div class="flex flex-1 space-x-1">
                                <svg class="icon flex  pt-1" viewBox="0 0 1024 1024" xmlns="http://www.w3.org/2000/svg" width="20" height="20"><path d="M443.733333 76.8C492.928 11.178667 597.333333 45.994667 597.333333 128v773.162667c0 82.474667-105.344 116.992-154.112 50.517333L277.077333 725.333333H170.666667a128 128 0 0 1-128-128v-170.666666a128 128 0 0 1 128-128h106.666666l166.4-221.866667zM512 128L345.6 349.866667a85.333333 85.333333 0 0 1-68.266667 34.133333H170.666667a42.666667 42.666667 0 0 0-42.666667 42.666667v170.666666a42.666667 42.666667 0 0 0 42.666667 42.666667h106.410666a85.333333 85.333333 0 0 1 68.778667 34.816L512 901.162667V128z" fill="#DFFFFF"></path><path d="M691.797333 178.090667A42.794667 42.794667 0 0 1 733.696 128c19.925333 0 37.077333 13.994667 40.533333 33.621333C786.090667 228.394667 810.666667 382.506667 810.666667 512s-24.576 283.562667-36.437334 350.378667a40.917333 40.917333 0 0 1-40.533333 33.621333 42.794667 42.794667 0 0 1-41.898667-50.090667C704.298667 772.565333 725.333333 631.765333 725.333333 512c0-119.765333-21.034667-260.565333-33.536-333.909333zM913.493333 213.333333c-28.8 0-49.92 29.610667-43.221333 57.642667C882.176 321.024 896 402.688 896 512s-13.824 190.976-25.728 241.024c-6.698667 28.032 14.421333 57.642667 43.221333 57.642667 15.445333 0 29.312-8.789333 34.133334-23.466667 12.501333-38.101333 33.706667-124.885333 33.706666-275.2s-21.205333-237.098667-33.706666-275.2c-4.821333-14.677333-18.688-23.466667-34.133334-23.466667z" fill="#DFFFFF"></path></svg>
                                <label>{{.Video_Sound}}</label>
                            </div>
                            <label for="switchVideoSound" class="flex items-center cursor-pointer">
                                <!-- Switch Container -->
                                <div class="relative">
                                    <!-- Input -->
                                    <input id="switchVideoSound" type="checkbox" class="sr-only">
                                    <!-- Slider -->
                                    <div class="bg-gray-500 w-48 h-8 rounded-full"></div>
                                    <!-- Dot -->
                                    <div class="will-change-transform absolute left-1 top-1 bg-slate-200 w-6 h-6 rounded-full transition transform"></div>
                                </div>
                            </label>
                        </div>
                        <div class="flex items-center justify-between">
                            <div class="flex flex-1 space-x-1">
                                <svg class="icon flex  pt-1" viewBox="0 0 1024 1024" xmlns="http://www.w3.org/2000/svg" width="20" height="24"><path d="M511.94 512m-367.52 0a367.52 367.52 0 1 0 735.04 0 367.52 367.52 0 1 0-735.04 0Z" fill="#BEDEFF"></path><path d="M357.63 418.58H253.07v-61.87a238.3 238.3 0 0 0 42.69-3.71 125.17 125.17 0 0 0 37.12-12.68 90.42 90.42 0 0 0 28.77-24.44q12.06-15.46 18.87-39.6h63.73v464h-86.62zM540.1 473a71 71 0 0 1-16.71-20.73q-6.5-12.06-9.9-29.08t-3.4-41.76a117.22 117.22 0 0 1 6.5-37.74 93.57 93.57 0 0 1 20.73-34.34q14.23-15.15 37.12-25.06t55.68-9.9q64.34 0 91.26 30.32t26.91 89.09a199.25 199.25 0 0 1-2.47 33.1 82.57 82.57 0 0 1-9 26.29 68.12 68.12 0 0 1-17.94 20.73q-11.46 9-29.39 16.4v1.24Q729.1 500.25 744 529t14.85 79.5q0 38.37-8.66 65.27t-25.06 43.62a97.74 97.74 0 0 1-39.91 24.44q-23.52 7.73-53.21 7.73-37.12 0-62.18-8.66T529 714.63Q513.18 697 506.37 670.7t-6.8-61.56q0-26 3.4-44.86a104.34 104.34 0 0 1 11.45-33.1 84.82 84.82 0 0 1 20.11-24.13q12.06-9.89 30-17.94A131.48 131.48 0 0 1 540.1 473z m47 165.81a66.62 66.62 0 0 0 4.95 21.65 32.28 32.28 0 0 0 13 14.85q9 5.57 25.06 6.19 15.46-1.23 24.13-8a39.59 39.59 0 0 0 12.68-17.32 76.53 76.53 0 0 0 4.64-23.82q0.61-13.3 0.62-28.15 0-16.71-0.93-31.55a86.72 86.72 0 0 0-5.26-26A39.25 39.25 0 0 0 653 529q-8.67-6.5-24.13-6.5t-24.13 5.88a34.41 34.41 0 0 0-12.68 15.47q-4 9.6-4.95 23.2t-0.93 29.7v14.85q0.01 14.86 0.94 27.23z m63.73-184.68a39.06 39.06 0 0 0 11.45-16.09 75.29 75.29 0 0 0 4.64-21.35q0.93-11.75 0.93-22.27 0-26.59-10.21-39.29t-26.91-12.68q-12.38 0-20.42 4.64a31.8 31.8 0 0 0-12.37 12.68 55.91 55.91 0 0 0-5.88 18.56 152.7 152.7 0 0 0-1.55 22.27 178.65 178.65 0 0 0 1.24 21 62.3 62.3 0 0 0 5.25 19.25 35.73 35.73 0 0 0 11.76 14.23q7.73 5.57 20.73 5.57 13.61 0 21.35-6.5z" fill="#79B3E8"></path><path d="M511.94 102c-226.44 0-410 183.56-410 410s183.56 410 410 410 410-183.56 410-410-183.56-410-410-410z m-355 410c0-196.06 158.94-355 355-355a353.6 353.6 0 0 1 230.82 85.29L242.23 742.82A353.6 353.6 0 0 1 156.94 512z m355 355a353.6 353.6 0 0 1-230.82-85.29l500.53-500.53A353.6 353.6 0 0 1 866.94 512c0 196.06-158.94 355-355 355z" fill="#FF6AA8"></path></svg>
                                <label>{{.Show_18}}</label>
                            </div>
                            <label for="switchShow18" class="flex items-center cursor-pointer">
                                <!-- Switch Container -->
                                <div class="relative">
                                    <!-- Input -->
                                    <input id="switchShow18" type="checkbox" class="sr-only">
                                    <!-- Slider -->
                                    <div class="bg-gray-500 w-48 h-8 rounded-full"></div>
                                    <!-- Dot -->
                                    <div class="will-change-transform absolute left-1 top-1 bg-slate-200 w-6 h-6 rounded-full transition transform"></div>
                                </div>
                            </label>
                        </div>
                        <div class="flex items-center justify-between">
                            <div class="flex flex-1 space-x-1">
                                <svg class="icon  flex  pt-1" viewBox="0 0 1024 1024" xmlns="http://www.w3.org/2000/svg" width="20" height="20"><path d="M896.5 286.6L737.4 445.7l26.5 26.5c73.1 73.1 73.1 192.1 0 265.2L604.8 896.5c-43.9 43.9-115.2 43.9-159.1 0l-106-106-132.6-132.6-79.5-79.5c-43.9-43.9-43.9-115.2 0-159.1l159.1-159.1c73.1-73.1 192.1-73.1 265.2 0l26.5 26.5 159.1-159.1c43.9-43.9 115.2-43.9 159.1 0 43.8 43.8 43.8 115.1-0.1 159z m-583.4 53L180.5 472.2c-14.6 14.6-14.6 38.4 0 53.1l53 53 53-53c14.6-14.6 38.4-14.6 53 0 14.6 14.6 14.6 38.4 0 53l-53 53 79.5 79.5 53-53c14.6-14.6 38.4-14.6 53 0 14.6 14.6 14.6 38.4 0 53l-53 53 79.6 79.6c14.6 14.6 38.4 14.6 53 0l132.6-132.6-371.1-371.2c0 0.1 0 0.1 0 0z m530.4-159c-14.6-14.6-38.4-14.6-53 0L604.8 366.2c-14.7 14.7-38.4 14.7-53 0l-53-53.1c-34.5-34.5-85.9-41.4-127.7-21.6L732.5 653c19.8-41.8 12.9-93.2-21.6-127.7l-53-53.1c-14.7-14.6-14.7-38.4 0-53l185.6-185.6c14.6-14.7 14.6-38.4 0-53z" p-id="17757" fill="#DFFFFF"></path></svg>
                                <label for="AppCache" class="">{{.Cache}}</label>
                            </div>
                            <div onclick="this.classList.add('cursor-progress');this.classList.add('animate-bounce');ipc.emit('clearAppCache',(result=>{this.classList.remove('cursor-progress');this.classList.remove('animate-bounce');}))"
                            class="px-4 py-1 h-8 w-48  rounded-lg bg-emerald-500  hover:bg-emerald-400  shadow-lg shadow-emerald-500/50" >{{.Clear}} {{.Cache}}</div>
                        </div>
                        <div class="flex items-center justify-between">
                            <div class="flex flex-1 space-x-1">
                                <svg class="icon  flex  pt-1" viewBox="0 0 1024 1024" xmlns="http://www.w3.org/2000/svg" width="20" height="20"><path d="M919.3728 512c0-225.0752-182.272-407.424-407.424-407.424-225.152 0-407.3216 182.3488-407.3216 407.424 0 225.0752 182.3488 407.3216 407.424 407.3216 225.0752 0 407.3216-182.272 407.3216-407.3216zM972.8 512c0 254.6176-206.208 460.8-460.8 460.8C257.3056 972.8 51.2 766.5152 51.2 512s206.208-460.8 460.8-460.8C766.6944 51.2 972.8 257.3824 972.8 512z m-473.344 250.368c-28.7744 7.7568-47.0528-0.1536-51.0976-22.4768-3.2512-18.2784 2.6112-59.392 16.4608-127.8976l3.7888-18.2784c-0.3584 1.7152 9.4464-45.0816 11.776-56.7808 3.968-19.712 6.5792-33.664 8.0128-44.288 0.896-7.1168-0.8192-12.5184-6.1952-14.6688-3.8912-1.536-7.8336-0.64-12.544 1.536a57.4208 57.4208 0 0 0-11.3152 7.3728c-4.4032 3.2512-12.416 8.448-21.76 13.7728-6.2464 3.5072-12.416 6.0928-17.92 8.7296-8.7808 2.4576-14.336 2.176-16.768-0.8448-2.0736-4.0448-0.8704-7.8592 3.6096-11.4944a1177.6 1177.6 0 0 1 18.9952-13.7728c14.1312-9.984 29.0816-19.968 44.1856-29.2352 11.52-7.1168 22.784-13.5936 33.408-19.1744 36.2496-19.072 63.7952-26.9056 77.3888-20.7872 15.2064 6.912 16.2816 33.7408 4.9408 75.6992-2.7904 10.24-6.1952 21.0432-10.24 32.8448-3.072 8.8064-17.2032 46.4384-18.0992 50.7648-5.5808 23.6544-15.36 59.392-12.1088 82.688 5.12 37.12 31.3856 43.776 70.016 14.2336 1.92-1.4592 4.7872-0.64 3.9168 1.3824-5.6832 7.3984-9.4464 10.9568-20.608 23.3728-31.1296 34.6624-67.4048 59.2128-97.8176 67.328z m13.5936-484.0192c1.6384-31.5904 27.5456-55.6288 57.7024-53.9136 30.1568 1.792 53.2736 28.7232 51.6608 60.3136-1.792 31.488-27.648 55.6288-57.5232 53.8112-30.208-1.792-53.4528-28.6976-51.84-60.2112z" fill="#DFFFFF" p-id="19775"></path></svg>
                                <label class="">{{.Version}}</label>
                            </div>
                            <div class="mr-16 flex flex-1 space-x-2">
                                <label class="" id="version">V0.0.0.0</label>
                                <label class="text-rose-700 hidden" id="lastVersion">V0.0.0.0</label>
                                <label class="" id="softVersion">[x.x.x.x]</label>
                            </div>

                            <div id="checkUpdateBtn" class="px-4 py-1 h-8 w-48 rounded-lg bg-emerald-500  hover:bg-emerald-400 shadow-lg shadow-emerald-500/50" >{{.Check}} {{.Update}}</div>
                        </div>
                    </div>
                </div>

                <!-- Steam Settings -->
                <div class=" border-b pb-4 border-dashed ">
                    <h3 class="text-lg font-semibold ">Steam</h3>
                    <div class="mt-2 space-y-2">
                        <div class="flex items-center justify-between">
                            <div class="flex flex-1 space-x-1">
                                <svg class="icon flex  pt-1" viewBox="0 0 1024 1024" xmlns="http://www.w3.org/2000/svg" width="20" height="20"><path d="M512.62 863.08c-13.26 0-23.63-9.12-23.63-19.9V709.72c0-11.19 10.78-19.9 23.63-19.9s23.63 9.12 23.63 19.9v133.47c0 11.18-10.78 19.89-23.63 19.89z m127.25 0c-13.26 0-23.63-9.12-23.63-19.9V709.72c0-11.19 10.78-19.9 23.63-19.9 13.26 0 23.63 9.12 23.63 19.9v133.47c0.41 11.18-10.36 19.89-23.63 19.89z m-254.91 0c-13.26 0-23.63-9.12-23.63-19.9V709.72c0-11.19 10.78-19.9 23.63-19.9 13.26 0 23.63 9.12 23.63 19.9v133.47c-0.01 11.18-10.37 19.89-23.63 19.89z" fill="#DFFFFF" p-id="20941"></path><path d="M387.86 299.37l-0.41 107.35H198.02l-0.41 433.15 629.62 0.41 0.83-433.15-193.98-0.41V299.37c0.41-64.66-58.44-126.01-124.35-126.01-63.83 0-121.45 59.69-121.86 124.35v1.66z m-51.81 54.29v-43.94c-0.41-99.89 71.71-181.13 171.19-181.55 99.89-0.41 176.99 80 177.4 179.48v46.42h131.4c37.3 0 67.56 30.26 67.56 67.98l-0.41 406.21c0 37.3-30.26 67.56-67.98 67.56l-607.24-0.41c-37.3 0-67.56-30.26-67.56-67.98l0.41-406.21c0-37.3 30.26-67.56 67.98-67.56h127.25z" fill="#DFFFFF" p-id="20942"></path><path d="M188.49 513.66h667.33v53.88H188.49z" fill="#DFFFFF" p-id="20943"></path></svg>
                                <label class="">{{.Clear_Cache_On_Start}}</label>
                            </div>
                            <div onclick="this.classList.add('cursor-progress');this.classList.add('animate-bounce');ipc.emit('clearSteamCache',(result=>{this.classList.remove('cursor-progress');this.classList.remove('animate-bounce');}))"
                                class="px-4 py-1 h-8 w-48  rounded-lg bg-emerald-500  hover:bg-emerald-400  shadow-lg shadow-emerald-500/50" >{{.Clear}} {{.Cache}}</div>
                            <label for="switchSteamClearCacheOnStart" class="flex items-center cursor-pointer">
                                <!-- Switch Container -->
                                <div class="relative">
                                    <!-- Input -->
                                    <input id="switchSteamClearCacheOnStart" type="checkbox" class="sr-only">
                                    <!-- Slider -->
                                    <div class="bg-gray-500 w-48 h-8 rounded-full"></div>
                                    <!-- Dot -->
                                    <div class="will-change-transform absolute left-1 top-1 bg-slate-200 w-6 h-6 rounded-full transition transform"></div>
                                </div>
                            </label>
                        </div>
                        
                        <div class="flex items-center justify-between">
                            <div class="flex flex-1 space-x-1">
                                <svg class="icon flex  pt-1" viewBox="0 0 1088 1024" xmlns="http://www.w3.org/2000/svg" width="20" height="20"><path d="M765.632 64H258.368a64 64 0 0 0-60.288 42.56L0 663.232v256.768h1024v-256.768l-198.08-556.672A64 64 0 0 0 765.632 64zM348.032 291.584l54.784 58.432c-32.384 42.816-24 89.216 6.784 121.6 44.416 46.4 124.416 54.784 180.8 18.816 57.984-37.632 63.232-109.632 18.816-155.648-18.816-20.352-46.016-35.968-83.584-41.152l-8.448 63.168-105.984-109.568L542.784 160l-8.384 63.232c56.384 8.32 105.984 34.368 140.032 69.952 76.8 78.848 61.568 191.616-30.848 251.648-92.352 59.968-226.752 46.4-300.352-30.848-60.032-61.184-65.28-153.984 4.8-222.4z m590.72 542.848H85.248V705.92h853.248v128.448h0.384z m-128-63.232c0-11.968 10.432-22.4 22.08-22.4 11.968 0 21.952 10.432 21.952 22.4 0 12.032-10.368 20.416-21.952 20.416-12.032 0-22.016-10.432-22.016-20.416z" fill="#DFFFFF" p-id="35841"></path></svg>                                
                                <label for="steamPowerMode">{{.Steam_Power_mode}}</label>
                            </div>
                           <select id="steamPowerMode" class="appearance-none w-48 rounded-lg px-3 py-1 bg-gray-800 
                                     border border-blue-300 focus:outline-none focus:ring-1 focus:ring-emerald-500 focus:border-blue-500"
                                    onchange="ipc.emit('changeSteamPowerMode',[this.value]);">
                                <option value="pure">{{.Pure_mode}}</option>
                                <option value="hid">{{.Hid_mode}}</option>
                            </select>
                        </div>
                        <div class="flex flex-1 items-center justify-between">
                            <div class="mt-2 space-y-2">
                                <div class="flex flex-1 space-x-1">
                                    <svg class="icon flex  pt-1" viewBox="0 0 1024 1024" xmlns="http://www.w3.org/2000/svg" width="20" height="20"><path d="M704 896v64H256v-64c128 0 128-38.4 128-64h192c0 22.4 0 64 128 64z" fill="#DFFFFF" opacity=".75" p-id="22928"></path><path d="M864 224v576h-768v-576H384v56.256l-41.344-41.408L206.72 374.656l224 224h98.304l224-224-135.744-135.808L576 280.256V192v32z" fill="#DFFFFF" opacity=".1" p-id="22929"></path><path d="M896 224v576l-32 32h-768l-32-32v-576l32-32H384v64H128v512h704V256H576V192h288z" fill="#DFFFFF" p-id="22930"></path><path d="M662.528 374.656l-160 160h-45.248l-160-160 45.248-45.312L448 434.752V0h64v434.752l105.28-105.408z" fill="#DFFFFF" p-id="22931"></path></svg>
                                    <label for="SteamInstallPath" class="">{{.Install_Path}}</label>
                                </div>
                            </div>
                            <div class="mt-2 space-y-2  mr-0 ">
                                <textarea  id="SteamInstallPath" readonly
                                        class="rounded-lg  py-1 mr-0 w-96 bg-gray-800   resize-y select-all
                                        focus:ring-offset-2 border border-gray-300 focus:outline-none focus:ring-1 focus:ring-emerald-500 focus:border-blue-500"
                                        >{{.Not_found_the_installation_path_for_Steam}}</textarea>
                            </div>
                            <div id="ChangeSteamRootPath"
                            for="SteamInstallPath"  class="px-4 py-1 h-8 w-48  rounded-lg bg-emerald-500 hover:bg-emerald-400  shadow-lg shadow-emerald-500/50" >{{.Change}}</div>
                        </div>
                    </div>
                </div>
                
                <!-- About Settings -->
               <!-- <div class=" border-b pb-4 border-dashed ">
                    <h3 class="text-lg font-semibold ">{{.About}}</h3>
                    <div class="mt-2 space-y-2">
                        <div class="flex items-center justify-between">
                            <div class="flex flex-1 space-x-1">
                                <svg class="icon flex  pt-1" viewBox="0 0 1327 1024"  xmlns="http://www.w3.org/2000/svg" width="24" height="24"><path d="M43.060245 31.973878a11.776 11.776 0 0 1-1.891265 1.619591C15.986939 56.351347 0 89.129796 0 125.701224v610.878694c0 74.501224 60.395102 134.896327 134.86498 134.896327h637.241469a33.290449 33.290449 0 0 0 33.311347-33.311347 33.290449 33.290449 0 0 0-33.311347-33.332245H134.86498c-37.637224 0-68.513959-30.605061-68.51396-68.524408V125.701224c0-6.238041 1.358367-12.193959 2.97796-17.878204l471.499755 409.6a33.196408 33.196408 0 0 0 21.660734 8.118858c7.585959 0 15.443592-2.706286 21.671184-8.118858L1059.986286 104.280816c2.716735 6.781388 4.336327 13.824 4.336326 21.40996v237.578448a33.290449 33.290449 0 0 0 33.311347 33.321796 33.290449 33.290449 0 0 0 33.311347-33.332244V125.701224c0-68.545306-55.797551-124.342857-124.301061-124.342857H124.31151C93.163102 1.358367 64.72098 12.998531 43.049796 31.973878z m519.700898 416.360489L124.31151 67.719837h876.638041L562.761143 448.334367z m763.715918 508.478694a65.306122 65.306122 0 0 1-65.264326 65.295674H933.511837a65.306122 65.306122 0 0 1-65.274776-65.295674v-190.171428c0-35.484735 28.713796-64.470204 64.188082-65.013551v-68.806531c0-91.021061 73.93698-164.978939 164.926694-164.978939 91.000163 0 164.937143 73.957878 164.937143 164.978939v68.806531c35.474286 0.543347 64.177633 29.528816 64.177632 65.013551v190.171428z m-228.832653-422.59853c-54.439184 0-98.857796 44.157388-98.586122 98.60702v68.806531h197.151347v-68.806531c0-54.449633-44.13649-98.60702-98.575674-98.60702z m162.481633 421.511836V768H934.870204v187.736816h325.255837z" fill="#20A0FF" p-id="26667"></path></svg>
                                <label class="">{{.Link}} {{.Email}}</label>
                            </div>
                            <label onClick="ipc.emit('openUrl',['mailto://LuckyGameTools@gmail.com'])"
                             class="will-change-auto select-all transition ease-in-out duration-700 hover:scale-125  hover:cursor-text">LuckyGameTools@gmail.com</label>
                        </div>
                    </div>
                    <div class="mt-2 space-y-2">
                        <div class="flex items-center justify-between">
                            <div class="flex flex-1 space-x-1">
                                <svg class="icon flex pt-1" viewBox="0 0 1024 1024"  xmlns="http://www.w3.org/2000/svg" width="24" height="24"><path d="M679.424 746.862l84.005-395.996c7.424-34.852-12.581-48.567-35.438-40.009L234.277 501.138c-33.72 13.13-33.134 32-5.706 40.558l126.282 39.424 293.156-184.576c13.714-9.143 26.295-3.986 16.018 5.157L426.898 615.973l-9.143 130.304c13.13 0 18.871-5.706 25.71-12.581l61.696-59.429 128 94.282c23.442 13.129 40.01 6.29 46.3-21.724zM1024 512c0 282.843-229.157 512-512 512S0 794.843 0 512 229.157 0 512 0s512 229.157 512 512z" fill="#1296DB" p-id="4245"></path></svg>
                                <label class="">{{.Link}} TG</label>
                            </div>
                            <label onClick="ipc.emit('openUrl',['https://t.me/luckygametools'])"
                            class="will-change-auto select-all transition ease-in-out duration-700 hover:scale-125  hover:cursor-text">https://t.me/luckygametools</label>
                        </div>
                    </div>
                </div>-->

                <div class="pb-4 border-dashed flex items-center justify-center">
                    <div onclick="ipc.emit('window-quit')"
                     class="px-4 py-1 h-8 text-center rounded-lg w-48 bg-red-500  hover:bg-red-400 shadow-lg shadow-red-500/50" >{{.Quit}}</div>
                </div>
            </div>
          <div class="flex justify-between items-center pb-3 h-8"></div>
        </div>
    </div>
    `;
    document.body.firstElementChild.appendChild(newDiv);
    settingElm = document.getElementById('setting');

    window.addEventListener('click', (event) => {
        if (event.target === settingElm) {
            settingElm.classList.add('hidden');
        }
    });

    document.getElementById('checkUpdateBtn').addEventListener('click',function () {
        this.classList.add('cursor-progress');
        this.classList.add('animate-bounce');
        this.setAttribute('disabled', true);
        ipc.emit('checkUpdate', (result => {
            this.classList.remove('cursor-progress');
            this.classList.remove('animate-bounce');
            this.removeAttribute('disabled');
            flushVersion();
            if (!result){
                showMsg("{{.The_current_version_is_the_latest_version}}",2000);
            }
        }))
    })

    let switchSteamClearCacheOnStart = document.getElementById('switchSteamClearCacheOnStart');
    switchSteamClearCacheOnStart.addEventListener('change',function (){
        if (switchSteamClearCacheOnStart.checked) {
            ipc.emit('switchSteamClearCacheOnStart',[true],(result=>{
                switchSteamClearCacheOnStart.nextElementSibling.classList.remove('bg-gray-500')
                switchSteamClearCacheOnStart.nextElementSibling.classList.add('bg-emerald-500')

                switchSteamClearCacheOnStart.nextElementSibling.nextElementSibling.classList.add('translate-x-40')
            }))
        }else{
            ipc.emit('switchSteamClearCacheOnStart',[false],(result=>{
                switchSteamClearCacheOnStart.nextElementSibling.classList.remove('bg-emerald-500')
                switchSteamClearCacheOnStart.nextElementSibling.classList.add('bg-gray-500')

                switchSteamClearCacheOnStart.nextElementSibling.nextElementSibling.classList.remove('translate-x-40')
            }))
        }
    })

    let switchAutoStartBySys = document.getElementById('switchAutoStartBySys');
    switchAutoStartBySys.addEventListener('change',function (){
        if (switchAutoStartBySys.checked) {
            ipc.emit('switchAutoStartBySys',[true],(result=>{
                if (result != "") {
                    alertMsg(result,3000);
                    return
                }
                switchAutoStartBySys.nextElementSibling.classList.remove('bg-gray-500')
                switchAutoStartBySys.nextElementSibling.classList.add('bg-emerald-500')

                switchAutoStartBySys.nextElementSibling.nextElementSibling.classList.add('translate-x-40')
            }))
        }else{
            ipc.emit('switchAutoStartBySys',[false],(result=>{
                if (result != "") {
                    alertMsg(result,3000);
                    return
                }
                switchAutoStartBySys.nextElementSibling.classList.remove('bg-emerald-500')
                switchAutoStartBySys.nextElementSibling.classList.add('bg-gray-500')

                switchAutoStartBySys.nextElementSibling.nextElementSibling.classList.remove('translate-x-40')
            }))
        }
    })

    let switchStartMinimized = document.getElementById('switchStartMinimized');
    switchStartMinimized.addEventListener('change',function (){
        if (switchStartMinimized.checked) {
            ipc.emit('switchStartMinimized',[true],(result=>{
                if (result != "") {
                    alertMsg(result,3000);
                    return
                }
                switchStartMinimized.nextElementSibling.classList.remove('bg-gray-500')
                switchStartMinimized.nextElementSibling.classList.add('bg-emerald-500')

                switchStartMinimized.nextElementSibling.nextElementSibling.classList.add('translate-x-40')
            }))
        }else{
            ipc.emit('switchStartMinimized',[false],(result=>{
                if (result != "") {
                    alertMsg(result,3000);
                    return
                }
                switchStartMinimized.nextElementSibling.classList.remove('bg-emerald-500')
                switchStartMinimized.nextElementSibling.classList.add('bg-gray-500')

                switchStartMinimized.nextElementSibling.nextElementSibling.classList.remove('translate-x-40')
            }))
        }
    })

    let switchVideoSound = document.getElementById('switchVideoSound');
    switchVideoSound.addEventListener('change',function (){
        if (switchVideoSound.checked) {
            ipc.emit('switchVideoSound',[true],(result=>{
                if (result != "") {
                    alertMsg(result,3000);
                    return
                }
                switchVideoSound.nextElementSibling.classList.remove('bg-gray-500')
                switchVideoSound.nextElementSibling.classList.add('bg-emerald-500')

                switchVideoSound.nextElementSibling.nextElementSibling.classList.add('translate-x-40')
            }))
        }else{
            ipc.emit('switchVideoSound',[false],(result=>{
                if (result != "") {
                    alertMsg(result,3000);
                    return
                }
                switchVideoSound.nextElementSibling.classList.remove('bg-emerald-500')
                switchVideoSound.nextElementSibling.classList.add('bg-gray-500')

                switchVideoSound.nextElementSibling.nextElementSibling.classList.remove('translate-x-40')
            }))
        }
    })

    let switchShow18 = document.getElementById('switchShow18');
    switchShow18.addEventListener('change',function (){
        if (switchShow18.checked) {
            ipc.emit('switchShow18',[true],(result=>{
                if (result != "") {
                    alertMsg(result,3000);
                    return
                }
                switchShow18.nextElementSibling.classList.remove('bg-gray-500')
                switchShow18.nextElementSibling.classList.add('bg-emerald-500')

                switchShow18.nextElementSibling.nextElementSibling.classList.add('translate-x-40')
            }))
        }else{
            ipc.emit('switchShow18',[false],(result=>{
                if (result != "") {
                    alertMsg(result,3000);
                    return
                }
                switchShow18.nextElementSibling.classList.remove('bg-emerald-500')
                switchShow18.nextElementSibling.classList.add('bg-gray-500')

                switchShow18.nextElementSibling.nextElementSibling.classList.remove('translate-x-40')
            }))
        }

        document.getElementById('gameListFlush').click();
    })

    document.getElementById('ChangeSteamRootPath').addEventListener('click',function (){
        ipc.emit('selectSteamRoot',(result=>{
            if (result.success) {
                document.getElementById('SteamInstallPath').textContent=result.selectPath;
                showMsg("{{.Need_to_restart_the_application_to_be_available}}",6666)
            }else{
                if (result.reason == null || result.reason == "") {

                }else{
                    alertMsg(result.reason)
                }
            }
        }))
    })
}

function flushVersion(){
    ipc.emit('getApplicationVersion', (result => {
        result=result.split(",")
        document.getElementById('version').textContent = result[0];
        document.getElementById('lastVersion').textContent = 'new:' + result[1];
        if (result[0] != result[1]) {
            document.getElementById('lastVersion').classList.remove('hidden')
        }
        document.getElementById('softVersion').textContent = result[2];

    }))
}

function showSetting(){
    createOrShowSettingUi()
    ipc.emit('getMySettings',(result=>{
        const resultUserData = JSON.parse(result);
        document.getElementById('language').value=resultUserData.i18n;
        document.getElementById('steamPowerMode').value=resultUserData.steamPowerMode;


        let switchSteamClearCacheOnStart = document.getElementById('switchSteamClearCacheOnStart');
        switchSteamClearCacheOnStart.checked =resultUserData.steamClearCacheOnStart=='true';

        if (switchSteamClearCacheOnStart.checked) {
            switchSteamClearCacheOnStart.nextElementSibling.classList.remove('bg-gray-500')
            switchSteamClearCacheOnStart.nextElementSibling.classList.add('bg-emerald-500')

            switchSteamClearCacheOnStart.nextElementSibling.nextElementSibling.classList.add('translate-x-40')
        }else{
            switchSteamClearCacheOnStart.nextElementSibling.classList.remove('bg-emerald-500')
            switchSteamClearCacheOnStart.nextElementSibling.classList.add('bg-gray-500')

            switchSteamClearCacheOnStart.nextElementSibling.nextElementSibling.classList.remove('translate-x-40')
        }

        let switchAutoStartBySys = document.getElementById('switchAutoStartBySys');
        switchAutoStartBySys.checked =resultUserData.autoStartBySys;

        if (switchAutoStartBySys.checked) {
            switchAutoStartBySys.nextElementSibling.classList.remove('bg-gray-500')
            switchAutoStartBySys.nextElementSibling.classList.add('bg-emerald-500')

            switchAutoStartBySys.nextElementSibling.nextElementSibling.classList.add('translate-x-40')
        }else{
            switchAutoStartBySys.nextElementSibling.classList.remove('bg-emerald-500')
            switchAutoStartBySys.nextElementSibling.classList.add('bg-gray-500')

            switchAutoStartBySys.nextElementSibling.nextElementSibling.classList.remove('translate-x-40')
        }

        let switchStartMinimized = document.getElementById('switchStartMinimized');
        switchStartMinimized.checked =resultUserData.startMinimized;

        if (switchStartMinimized.checked) {
            switchStartMinimized.nextElementSibling.classList.remove('bg-gray-500')
            switchStartMinimized.nextElementSibling.classList.add('bg-emerald-500')
            switchStartMinimized.nextElementSibling.nextElementSibling.classList.add('translate-x-40')
        }else{
            switchStartMinimized.nextElementSibling.classList.remove('bg-emerald-500')
            switchStartMinimized.nextElementSibling.classList.add('bg-gray-500')
            switchStartMinimized.nextElementSibling.nextElementSibling.classList.remove('translate-x-40')
        }

        let switchVideoSound = document.getElementById('switchVideoSound');
        switchVideoSound.checked =resultUserData.trunOnVideoSound=='true';

        if (switchVideoSound.checked) {
            switchVideoSound.nextElementSibling.classList.remove('bg-gray-500')
            switchVideoSound.nextElementSibling.classList.add('bg-emerald-500')
            switchVideoSound.nextElementSibling.nextElementSibling.classList.add('translate-x-40')
        }else{
            switchVideoSound.nextElementSibling.classList.remove('bg-emerald-500')
            switchVideoSound.nextElementSibling.classList.add('bg-gray-500')
            switchVideoSound.nextElementSibling.nextElementSibling.classList.remove('translate-x-40')
        }

        let switchShow18 = document.getElementById('switchShow18');
        switchShow18.checked =resultUserData.show18;

        if (switchShow18.checked) {
            switchShow18.nextElementSibling.classList.remove('bg-gray-500')
            switchShow18.nextElementSibling.classList.add('bg-emerald-500')
            switchShow18.nextElementSibling.nextElementSibling.classList.add('translate-x-40')
        }else{
            switchShow18.nextElementSibling.classList.remove('bg-emerald-500')
            switchShow18.nextElementSibling.classList.add('bg-gray-500')
            switchShow18.nextElementSibling.nextElementSibling.classList.remove('translate-x-40')
        }

    }))

    flushVersion()

    ipc.emit('getSteamInstallPath',(result=>{
        console.log(result)
        document.getElementById('SteamInstallPath').textContent=result;
    }))
}
