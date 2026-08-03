document.addEventListener("DOMContentLoaded", function () {
    const searchForm = document.querySelector(".search-form");
    if (!searchForm) {
        return;
    }

    const searchInput = searchForm.querySelector("input[name='q']");
    const searchButton = searchForm.querySelector("button");

    //Focus the search box when the page loads
    searchInput.focus();

    //Prevent submitting empty searches
    searchForm.addEventListener("submit", function(event) {

        const query = searchInput.value.trim();

        if (query==="") {
            event.preventDefault();
            alert("Please enter an artist name.");
            searchInput.focus();
            return;
        }

        //Disable button to prevent multiple submissions
        searchButton.disabled = true;
        searchButton.textContent = "seaching...";

    });

    //Restore button when navigating back to the page
    window.addEventListener("pageshow", function(){
        searchButton.disabled = false;
        searchButton.textContent = "Search";
    });

    //Pressing Escape clears the search input
    searchInput.addEventListener("keydown", function(event) {
        if (event.key === "Escape") {
            searchInput.value = "";
        }
    });
});